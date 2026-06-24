package repositories

import (
    "context"
    "database/sql"
    "time"

    "github.com/google/uuid"
)

type EmailVerification struct {
    ID        uuid.UUID
    UserID    uuid.UUID
    TokenHash string
    ExpiresAt time.Time
    UsedAt    sql.NullTime
}

type User struct {
    ID            uuid.UUID
    Username      string
    Email         string
    PasswordHash  string
    DisplayName   sql.NullString
    Bio           sql.NullString
    AvatarPath    sql.NullString
    IsActive      bool
    EmailVerified bool
}

func (r *UserRepository) FindEmailVerificationByTokenHash(ctx context.Context, tokenHash string) (*EmailVerification, error) {
    var verification EmailVerification
    err := r.DB.QueryRowContext(ctx, `SELECT id, user_id, token_hash, expires_at, used_at FROM email_verifications WHERE token_hash=$1`, tokenHash).Scan(&verification.ID, &verification.UserID, &verification.TokenHash, &verification.ExpiresAt, &verification.UsedAt)
    if err != nil {
        return nil, err
    }
    return &verification, nil
}

func (r *UserRepository) VerifyEmail(ctx context.Context, userID uuid.UUID) error {
    _, err := r.DB.ExecContext(ctx, `UPDATE users SET email_verified = true, is_active = true, updated_at = now() WHERE id=$1`, userID)
    return err
}

func (r *UserRepository) MarkVerificationUsed(ctx context.Context, verificationID uuid.UUID) error {
    _, err := r.DB.ExecContext(ctx, `UPDATE email_verifications SET used_at = now() WHERE id=$1`, verificationID)
    return err
}

func (r *UserRepository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
    var u User
    err := r.DB.QueryRowContext(ctx, `SELECT id, username, email, password_hash, display_name, bio, avatar_path, is_active, email_verified FROM users WHERE email=$1`, email).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Bio, &u.AvatarPath, &u.IsActive, &u.EmailVerified)
    if err != nil {
        return nil, err
    }
    return &u, nil
}

func (r *UserRepository) FindUserByID(ctx context.Context, id uuid.UUID) (*User, error) {
    var u User
    err := r.DB.QueryRowContext(ctx, `SELECT id, username, email, password_hash, display_name, bio, avatar_path, is_active, email_verified FROM users WHERE id=$1`, id).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.DisplayName, &u.Bio, &u.AvatarPath, &u.IsActive, &u.EmailVerified)
    if err != nil {
        return nil, err
    }
    return &u, nil
}
