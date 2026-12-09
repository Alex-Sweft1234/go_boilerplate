package health

import (
	"context"
	"time"

	"boilerplate/internal/platform/database/migrations"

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

func (s *Service) Ready(ctx context.Context) error {
	checkCtx, cancel := context.WithTimeout(ctx, s.pingTimeout)
	defer cancel()

	return migrations.CheckApplied(checkCtx, s.db)
}
