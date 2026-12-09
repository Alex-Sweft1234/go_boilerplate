package user

import (
	"context"
	"time"

	"github.com/uptrace/bun"
)

type Repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, user *User) error {
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	_, err := r.db.NewInsert().Model(user).Returning("*").Exec(ctx)

	return err
}

func (r *Repository) FindByID(ctx context.Context, id int64) (*User, error) {
	user := new(User)

	err := r.db.NewSelect().Model(user).Where("id = ?", id).Scan(ctx)

	return user, err
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*User, error) {
	user := new(User)

	err := r.db.NewSelect().Model(user).Where("email = ?", email).Scan(ctx)

	return user, err
}

type ProfileChanges struct {
	Name         *string
	Email        *string
	PasswordHash *string
}

func (r *Repository) Update(ctx context.Context, id int64, changes ProfileChanges) (*User, error) {
	user := new(User)

	query := r.db.NewUpdate().Model(user).Where("id = ?", id).Set("updated_at = ?", time.Now())

	if changes.Name != nil {
		query.Set("name = ?", *changes.Name)
	}

	if changes.Email != nil {
		query.Set("email = ?", *changes.Email)
	}

	if changes.PasswordHash != nil {
		query.Set("password_hash = ?", *changes.PasswordHash)
	}

	if err := query.Returning("*").Scan(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}
