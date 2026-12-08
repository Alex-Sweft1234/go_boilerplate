package health

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type Service struct {
	db          *bun.DB
	pingTimeout time.Duration
}

func NewService(db *bun.DB, pingTimeout time.Duration) *Service {
	return &Service{
		db:          db,
		pingTimeout: pingTimeout,
	}
}

func (s *Service) Ping(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, s.pingTimeout)
	defer cancel()

	return s.db.PingContext(pingCtx)
}
