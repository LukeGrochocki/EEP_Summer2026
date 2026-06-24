package repositories

import (
    "context"
    "database/sql"
    "time"

    "github.com/google/uuid"
)

type UserRepository struct {
    DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{DB: db}
}

func (r *UserRepository) ExistsByUsernameOrEmail(ctx context.Context, username, email string) (bool, error) {
    var one int
    err := r.DB.QueryRowContext(ctx, "SELECT 1 FROM users WHERE username=$1 OR email=$2 LIMIT 1", username, email).Scan(&one)
    if err != nil {
        if err == sql.ErrNoRows {
            return false, nil
        }
        return false, err
    }
    return true, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, username, email, passwordHash, displayName string) (uuid.UUID, error) {
    var id uuid.UUID
    err := r.DB.QueryRowContext(ctx, `INSERT INTO users (username, email, password_hash, display_name) VALUES ($1,$2,$3,$4) RETURNING id`, username, email, passwordHash, displayName).Scan(&id)
    if err != nil {
        return uuid.Nil, err
    }
    return id, nil
}

func (r *UserRepository) CreateEmailVerification(ctx context.Context, userID uuid.UUID, tokenHash string, expires time.Time) error {
    _, err := r.DB.ExecContext(ctx, `INSERT INTO email_verifications (user_id, token_hash, expires_at) VALUES ($1,$2,$3)`, userID, tokenHash, expires)
    return err
}
