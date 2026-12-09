package token

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/uptrace/bun"
)

var ErrInvalid = errors.New("invalid token")

type Service struct {
	db     *bun.DB
	secret []byte
	ttl    time.Duration
}

func NewService(db *bun.DB, secret []byte, ttl time.Duration) *Service {
	return &Service{db: db, secret: secret, ttl: ttl}
}

func (s *Service) Issue(userID int64) (string, time.Time, error) {
	now := time.Now()

	expiresAt := now.Add(s.ttl)

	claims := jwt.RegisteredClaims{
		ID:        rand.Text(),
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)

	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign token: %w", err)
	}

	return signed, expiresAt, nil
}

type Session struct {
	UserID    int64
	signature string
	expiresAt time.Time
}

type RevokedToken struct {
	bun.BaseModel `bun:"table:revoked_tokens"`
	Signature     string    `bun:"signature,pk"`
	ExpiresAt     time.Time `bun:"expires_at,notnull"`
}

func (s *Service) Verify(ctx context.Context, raw string) (Session, error) {
	var claims jwt.RegisteredClaims

	parsed, err := jwt.ParseWithClaims(
		raw,
		&claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return Session{}, ErrInvalid
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)

	if err != nil || userID <= 0 {
		return Session{}, ErrInvalid
	}

	session := Session{UserID: userID, signature: hex.EncodeToString(parsed.Signature), expiresAt: claims.ExpiresAt.Time}

	if err := s.CheckSession(ctx, session); err != nil {
		return Session{}, err
	}

	return session, nil
}

func (s *Service) CheckSession(ctx context.Context, session Session) error {
	if !time.Now().Before(session.expiresAt) {
		return ErrInvalid
	}

	revoked, err := s.db.NewSelect().Model((*RevokedToken)(nil)).Where("signature = ?", session.signature).Exists(ctx)

	if err != nil {
		return fmt.Errorf("check revoked token: %w", err)
	}

	if revoked {
		return ErrInvalid
	}

	return nil
}

func (s *Service) Revoke(ctx context.Context, session Session) error {
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*RevokedToken)(nil)).Where("expires_at <= ?", time.Now()).Exec(ctx); err != nil {
			return err
		}

		_, err := tx.NewInsert().Model(&RevokedToken{Signature: session.signature, ExpiresAt: session.expiresAt}).On("CONFLICT DO NOTHING").Exec(ctx)

		return err
	})
}
