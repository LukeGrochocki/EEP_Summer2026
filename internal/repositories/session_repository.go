package repositories

import (
    "context"
    "database/sql"
    "time"

    "github.com/google/uuid"
)

type SessionRepository struct {
    DB *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
    return &SessionRepository{DB: db}
}

func (r *SessionRepository) CreateSession(ctx context.Context, userID uuid.UUID, tokenHash, userAgent, ip string, ttl time.Duration) error {
    expires := time.Now().Add(ttl)
    _, err := r.DB.ExecContext(ctx, `INSERT INTO sessions (user_id, refresh_token_hash, user_agent, ip, expires_at) VALUES ($1,$2,$3,$4,$5)`, userID, tokenHash, userAgent, ip, expires)
    return err
}

func (r *SessionRepository) FindByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
    var s Session
    err := r.DB.QueryRowContext(ctx, `SELECT id, user_id, refresh_token_hash, user_agent, ip, created_at, expires_at, revoked_at FROM sessions WHERE refresh_token_hash=$1`, tokenHash).Scan(&s.ID, &s.UserID, &s.RefreshTokenHash, &s.UserAgent, &s.IP, &s.CreatedAt, &s.ExpiresAt, &s.RevokedAt)
    if err != nil {
        return nil, err
    }
    return &s, nil
}

func (r *SessionRepository) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
    _, err := r.DB.ExecContext(ctx, `UPDATE sessions SET revoked_at = now() WHERE id=$1`, sessionID)
    return err
}

func (r *SessionRepository) RevokeByTokenHash(ctx context.Context, tokenHash string) error {
    _, err := r.DB.ExecContext(ctx, `UPDATE sessions SET revoked_at = now() WHERE refresh_token_hash=$1`, tokenHash)
    return err
}

type Session struct {
    ID               uuid.UUID
    UserID           uuid.UUID
    RefreshTokenHash string
    UserAgent        string
    IP               string
    CreatedAt        time.Time
    ExpiresAt        time.Time
    RevokedAt        sql.NullTime
}

func (s *Session) IsRevoked() bool {
    return s.RevokedAt.Valid
}
