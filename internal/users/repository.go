package users

import (
	"context"
	"database/sql"
	"errors"

	"github.com/faizkhan-06/weir/internal/domain"
	"github.com/faizkhan-06/weir/internal/platform/idgen"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
)

type Repository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, u *domain.User) error {
	_, err := r.db.NewInsert().Model(u).Exec(ctx)
	if err != nil {
		var pgErr pgdriver.Error
		if errors.As(err, &pgErr) && pgErr.Field('C') == "23505" { // unique_violation
			return ErrEmailTaken
		}
		return err
	}
	return nil
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := new(domain.User)
	err := r.db.NewSelect().Model(u).Where("lower(email) = ?", email).Limit(1).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (r *Repository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	u := new(domain.User)
	err := r.db.NewSelect().Model(u).Where("id = ?", id).Limit(1).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return u, nil
}

func (r *Repository) CreateRefreshToken(ctx context.Context, t *domain.RefreshToken) error {
	t.ID = idgen.NextID()
	_, err := r.db.NewInsert().Model(t).Exec(ctx)
	return err
}

func (r *Repository) FindRefreshToken(ctx context.Context, hash []byte) (*domain.RefreshToken, error) {
	t := new(domain.RefreshToken)
	err := r.db.NewSelect().Model(t).Where("token_hash = ?", hash).Limit(1).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return t, nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, id int64) (bool, error) {
	res, err := r.db.NewUpdate().
		Model((*domain.RefreshToken)(nil)).
		Set("revoked_at = now()").
		Where("id = ?", id).
		Where("revoked_at IS NULL").
		Exec(ctx)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (r *Repository) RevokeAllRefreshTokens(ctx context.Context, userID int64) error {
	_, err := r.db.NewUpdate().
		Model((*domain.RefreshToken)(nil)).
		Set("revoked_at = now()").
		Where("user_id = ?", userID).
		Where("revoked_at IS NULL").
		Exec(ctx)
	return err
}

func (r *Repository) DeleteExpiredRefreshTokens(ctx context.Context) error {
	_, err := r.db.NewDelete().
		Model((*domain.RefreshToken)(nil)).
		Where("expires_at < now() - interval '7 days'").
		Exec(ctx)
	return err
}

func (r *Repository) AnyUserExists(ctx context.Context) (bool, error) {
	return r.db.NewSelect().
		Model((*domain.User)(nil)).
		WhereAllWithDeleted().
		Exists(ctx)
}

func (r *Repository) UpdatePassword(ctx context.Context, id int64, hash string) error {
	_, err := r.db.NewUpdate().
		Table("users").
		Set("password_hash = ?", hash).
		Set("must_change_password = FALSE").
		Set("updated_at = now()").
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Exec(ctx)
	return err
}
