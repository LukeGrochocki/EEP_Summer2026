package tests

import (
    "bytes"
    "database/sql"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "regexp"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/lukegrochocki/eep/internal/api"
    "github.com/lukegrochocki/eep/internal/config"
    "github.com/lukegrochocki/eep/internal/models"
    "github.com/lukegrochocki/eep/internal/services"
    "github.com/DATA-DOG/go-sqlmock"
)

func setupTestServer(t *testing.T) (*api.Server, sqlmock.Sqlmock) {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("sqlmock.New error: %v", err)
    }
    cfg := &config.Config{
        JWTSecret:       "test-secret",
        AccessTokenTTL:  time.Minute,
        RefreshTokenTTL: 24 * time.Hour,
    }
    server := api.NewServer(cfg, db, &services.MockEmailSender{})
    return server, mock
}

func TestRegisterEndpoint(t *testing.T) {
    server, mock := setupTestServer(t)
    router := server.Router

    mock.ExpectQuery(regexp.QuoteMeta("SELECT 1 FROM users WHERE username=$1 OR email=$2 LIMIT 1")).WithArgs("alice", "alice@example.com").WillReturnError(sql.ErrNoRows)
    mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO users (username, email, password_hash, display_name) VALUES ($1,$2,$3,$4) RETURNING id")).WithArgs("alice", "alice@example.com", sqlmock.AnyArg(), "Alice").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
    mock.ExpectExec(regexp.QuoteMeta("INSERT INTO email_verifications (user_id, token_hash, expires_at) VALUES ($1,$2,$3)")).WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1, 1))

    reqBody, _ := json.Marshal(models.RegisterRequest{Username: "alice", Email: "alice@example.com", Password: "password123", DisplayName: "Alice"})
    req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()

    router.ServeHTTP(w, req)
    if w.Code != http.StatusCreated {
        t.Fatalf("expected status 201 got %d body=%s", w.Code, w.Body.String())
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("sqlmock expectations not met: %v", err)
    }
}
