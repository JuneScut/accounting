package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"time"

	"accounting/apps/api/internal/domain"
)

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateUser(ctx context.Context, email string, passwordHash string) (domain.User, error) {
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO users (email, password_hash)
		VALUES (?, ?)
	`, email, passwordHash)
	if err != nil {
		return domain.User{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return domain.User{}, err
	}

	return r.GetUserByID(ctx, id)
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, string, error) {
	var user domain.User
	var passwordHash string
	var createdAt string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = ?
	`, email).Scan(&user.ID, &user.Email, &passwordHash, &createdAt)
	if err != nil {
		return domain.User{}, "", err
	}

	user.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return domain.User{}, "", err
	}

	return user, passwordHash, nil
}

func (r *AuthRepository) GetUserByID(ctx context.Context, id int64) (domain.User, error) {
	var user domain.User
	var createdAt string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email, created_at
		FROM users
		WHERE id = ?
	`, id).Scan(&user.ID, &user.Email, &createdAt)
	if err != nil {
		return domain.User{}, err
	}

	user.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func (r *AuthRepository) CreateSession(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO auth_sessions (user_id, token_hash, expires_at)
		VALUES (?, ?, ?)
	`, userID, hashSessionToken(token), expiresAt.Format(time.RFC3339))
	return err
}

func (r *AuthRepository) GetUserBySessionToken(ctx context.Context, token string, now time.Time) (domain.User, error) {
	var user domain.User
	var createdAt string
	err := r.db.QueryRowContext(ctx, `
		SELECT users.id, users.email, users.created_at
		FROM auth_sessions
		INNER JOIN users ON users.id = auth_sessions.user_id
		WHERE auth_sessions.token_hash = ? AND auth_sessions.expires_at > ?
	`, hashSessionToken(token), now.Format(time.RFC3339)).Scan(&user.ID, &user.Email, &createdAt)
	if err != nil {
		return domain.User{}, err
	}

	user.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func (r *AuthRepository) DeleteSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM auth_sessions WHERE token_hash = ?`, hashSessionToken(token))
	return err
}

func hashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
