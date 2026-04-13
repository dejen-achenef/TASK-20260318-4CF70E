package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"time"
)

type Repository interface {
	GetUserCredentialsByUsername(ctx context.Context, username string) (int64, string, error)
	StoreSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error
	ResolveUserByToken(ctx context.Context, tokenHash string, now time.Time) (int64, error)
	RevokeSession(ctx context.Context, tokenHash string, now time.Time) error
	GetCurrentUser(ctx context.Context, userID int64) (username, phoneEnc, idEnc string, err error)
	FindUserIDByPhoneIndex(ctx context.Context, phoneIndex string) (int64, error)
}

type SQLRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func HashToken(token, pepper string) string {
	sum := sha256.Sum256([]byte(token + ":" + pepper))
	return hex.EncodeToString(sum[:])
}

func (r *SQLRepository) GetUserCredentialsByUsername(ctx context.Context, username string) (int64, string, error) {
	var userID int64
	var passwordHash string
	err := r.db.QueryRowContext(ctx, "SELECT id, password_hash FROM users WHERE username = ?", username).Scan(&userID, &passwordHash)
	return userID, passwordHash, err
}

func (r *SQLRepository) StoreSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_sessions (user_id, token_hash, expires_at, revoked_at, created_at)
		VALUES (?, ?, ?, NULL, NOW())`, userID, tokenHash, expiresAt)
	return err
}

func (r *SQLRepository) ResolveUserByToken(ctx context.Context, tokenHash string, now time.Time) (int64, error) {
	var userID int64
	err := r.db.QueryRowContext(ctx, `
		SELECT user_id
		FROM user_sessions
		WHERE token_hash = ? AND revoked_at IS NULL AND expires_at > ?`, tokenHash, now).Scan(&userID)
	if err != nil {
		return 0, err
	}
	_, _ = r.db.ExecContext(ctx, "UPDATE user_sessions SET last_used_at = NOW() WHERE token_hash = ?", tokenHash)
	return userID, nil
}

func (r *SQLRepository) RevokeSession(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_sessions
		SET revoked_at = ?
		WHERE token_hash = ? AND revoked_at IS NULL`, now, tokenHash)
	return err
}

func (r *SQLRepository) GetCurrentUser(ctx context.Context, userID int64) (username, phoneEnc, idEnc string, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT username, IFNULL(phone_enc, ''), IFNULL(id_number_enc, '')
		FROM users WHERE id = ?`, userID).Scan(&username, &phoneEnc, &idEnc)
	return
}

func (r *SQLRepository) FindUserIDByPhoneIndex(ctx context.Context, phoneIndex string) (int64, error) {
	var userID int64
	err := r.db.QueryRowContext(ctx, "SELECT id FROM users WHERE phone_idx = ?", phoneIndex).Scan(&userID)
	return userID, err
}
