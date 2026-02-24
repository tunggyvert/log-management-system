package repository

import (
	"context"
	"database/sql"
	"errors"
	"log-backend/models"
)

type UserRepo interface {
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
}
type userRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) UserRepo {
	return &userRepo{db: db}
}

func (r *userRepo) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `SELECT id,tenant_id, username, password_hash, role FROM users WHERE username = $1`

	var user models.User
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.TenantID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
