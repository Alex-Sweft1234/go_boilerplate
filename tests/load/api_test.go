package load

import (
	"flag"
	"io"
	"math"
	"net/http"
	"os"
	"slices"
	"sync"
	"testing"
	"time"
)

var (
	loadURL         = flag.String("load-url", "", "URL of the GET endpoint")
	loadRPS         = flag.Int("load-rps", 50, "target requests per second")
	loadSeconds     = flag.Int("load-seconds", 30, "duration of the load in seconds")
	loadConcurrency = flag.Int("load-concurrency", 100, "maximum in-flight requests")
	loadMaxP95      = flag.Duration("load-max-p95", 250*time.Millisecond, "maximum p95 latency for HTTP 200")
	loadMaxErrors   = flag.Float64("load-max-errors", 0.01, "maximum fraction of failed requests")
)

func TestAPILoad(t *testing.T) {
	if *loadURL == "" {
		t.Skip("set -load-url to run the load test")
	}
	if *loadRPS < 1 || *loadRPS > int(time.Second) ||
		*loadSeconds < 1 || int64(*loadSeconds) > math.MaxInt64/int64(time.Second) || *loadRPS > math.MaxInt / *loadSeconds ||
		*loadConcurrency < 1 || *loadMaxP95 <= 0 || !(*loadMaxErrors >= 0 && *loadMaxErrors <= 1) {
		t.Fatal("invalid load settings: use positive RPS, duration, concurrency and p95, and an error fraction in [0, 1]")
	}

	req, err := http.NewRequest(http.MethodGet, *loadURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Hostname() == "" || (req.URL.Scheme != "http" && req.URL.Scheme != "https") || req.URL.User != nil {
		t.Fatal("-load-url must be an absolute HTTP(S) URL without credentials")
	}
	if token := os.Getenv("LOAD_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConnsPerHost = *loadConcurrency
	transport.MaxIdleConns = *loadConcurrency
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	t.Cleanup(client.CloseIdleConnections)

	if status, _, err := get(client, req); err != nil || status != http.StatusOK {
		t.Fatalf("preflight failed: HTTP %d, error: %v", status, err)
	}

	planned := *loadRPS * *loadSeconds
	duration := time.Duration(*loadSeconds) * time.Second
	inFlight := make(chan struct{}, min(*loadConcurrency, planned))
	var requests sync.WaitGroup
	var results sync.Mutex
	statuses := make(map[int]int)
	var latencies []time.Duration
	var transportErrors int
	sent := 0
	late := 0

	start := time.Now()
	timer := time.NewTimer(duration)
	defer timer.Stop()
	for i := range planned {
		second, slot := i / *loadRPS, i%*loadRPS
		offset := time.Duration(second)*time.Second + time.Duration(slot)*time.Second/time.Duration(*loadRPS)
		due := start.Add(offset)
		if delay := time.Until(due); delay > 0 {
			timer.Reset(delay)
			<-timer.C
		}
		// Avoid replaying an entire backlog as a burst after a scheduler pause.
		if time.Since(due) > 10*time.Millisecond {
			late++
			continue
		}
		select {
		case inFlight <- struct{}{}:
			sent++
			requests.Go(func() {
				defer func() { <-inFlight }()
				status, latency, err := get(client, req)
				results.Lock()
				defer results.Unlock()
				if err != nil {
					transportErrors++
					return
				}
				statuses[status]++
				if status == http.StatusOK {
					latencies = append(latencies, latency)
				}
			})
		default:
		}
	}
	requests.Wait()

	ok := len(latencies)
	dropped := planned - sent
	t.Logf("target=%d RPS sent=%.1f RPS successful=%.1f RPS requests=%d/%d dropped=%d statuses=%v transport_errors=%d",
		*loadRPS, float64(sent)/duration.Seconds(), float64(ok)/duration.Seconds(),
		sent, planned, dropped, statuses, transportErrors)
	if dropped > 0 {
		t.Errorf("target RPS was not sustained: %d late starts, %d skipped at the concurrency limit", late, dropped-late)
	}
	if ok == 0 {
		t.Fatal("no successful responses")
	}
	errorRate := float64(sent-ok) / float64(sent)
	slices.Sort(latencies)
	p95 := latencies[ok-ok/20-1]
	t.Logf("p95=%s (limit %s), errors=%.2f%% (limit %.2f%%)", p95, *loadMaxP95, 100*errorRate, *loadMaxErrors*100)
	if p95 > *loadMaxP95 || errorRate > *loadMaxErrors {
		t.Error("latency or error threshold exceeded")
	}
}

func get(client *http.Client, req *http.Request) (int, time.Duration, error) {
	start := time.Now()
	resp, err := client.Do(req.Clone(req.Context()))
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, time.Since(start), err
}
