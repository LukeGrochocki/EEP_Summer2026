package tests

import (
    "bytes"
    "crypto/sha256"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "regexp"
    "testing"
    "time"

    "github.com/google/uuid"
    "github.com/lukegrochocki/eep/internal/models"
    "github.com/lukegrochocki/eep/internal/services"
    "github.com/DATA-DOG/go-sqlmock"
)

func TestVerifyEmailEndpoint(t *testing.T) {
    server, mock := setupTestServer(t)
    router := server.Router

    rawToken := "verify-token-123"
    hashed := sha256.Sum256([]byte(rawToken))
    tokenHex := hex.EncodeToString(hashed[:])
    verificationID := uuid.New()
    userID := uuid.New()

    mock.ExpectQuery(regexp.QuoteMeta("SELECT id, user_id, token_hash, expires_at, used_at FROM email_verifications WHERE token_hash=$1")).WithArgs(tokenHex).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "token_hash", "expires_at", "used_at"}).AddRow(verificationID, userID, tokenHex, time.Now().Add(time.Hour), nil))
    mock.ExpectExec(regexp.QuoteMeta("UPDATE users SET email_verified = true, is_active = true, updated_at = now() WHERE id=$1")).WithArgs(userID).WillReturnResult(sqlmock.NewResult(1, 1))
    mock.ExpectExec(regexp.QuoteMeta("UPDATE email_verifications SET used_at = now() WHERE id=$1")).WithArgs(verificationID).WillReturnResult(sqlmock.NewResult(1, 1))

    req := httptest.NewRequest("GET", "/api/v1/auth/verify?token="+rawToken, nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status 200 got %d body=%s", w.Code, w.Body.String())
    }

    var resp map[string]string
    if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
        t.Fatalf("invalid response json: %v", err)
    }
    if resp["message"] != "email verified" {
        t.Fatalf("unexpected response: %v", resp)
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("sqlmock expectations not met: %v", err)
    }
}

func TestLoginEndpoint(t *testing.T) {
    server, mock := setupTestServer(t)
    router := server.Router

    passwordHash, err := services.HashPassword("password123")
    if err != nil {
        t.Fatalf("hash error: %v", err)
    }
    userID := uuid.New()

    mock.ExpectQuery(regexp.QuoteMeta("SELECT id, username, email, password_hash, display_name, bio, avatar_path, is_active, email_verified FROM users WHERE email=$1")).WithArgs("alice@example.com").WillReturnRows(sqlmock.NewRows([]string{"id", "username", "email", "password_hash", "display_name", "bio", "avatar_path", "is_active", "email_verified"}).AddRow(userID, "alice", "alice@example.com", passwordHash, "Alice", nil, nil, true, true))
    mock.ExpectExec(regexp.QuoteMeta("INSERT INTO sessions (user_id, refresh_token_hash, user_agent, ip, expires_at) VALUES ($1,$2,$3,$4,$5)")).WillReturnResult(sqlmock.NewResult(1, 1))

    reqBody, _ := json.Marshal(models.LoginRequest{Email: "alice@example.com", Password: "password123"})
    req := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status 200 got %d body=%s", w.Code, w.Body.String())
    }

    if w.Header().Get("Set-Cookie") == "" {
        t.Fatal("expected refresh cookie")
    }

    var resp map[string]string
    if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
        t.Fatalf("invalid response json: %v", err)
    }
    if resp["access_token"] == "" {
        t.Fatalf("expected access_token in response")
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("sqlmock expectations not met: %v", err)
    }
}

func TestRefreshEndpoint(t *testing.T) {
    server, mock := setupTestServer(t)
    router := server.Router

    refreshToken, refreshHash, err := services.NewRefreshToken()
    if err != nil {
        t.Fatalf("new refresh token error: %v", err)
    }
    sessionID := uuid.New()
    userID := uuid.New()
    userRow := sqlmock.NewRows([]string{"id", "username", "email", "password_hash", "display_name", "bio", "avatar_path", "is_active", "email_verified"}).AddRow(userID, "alice", "alice@example.com", "", "Alice", nil, nil, true, true)

    mock.ExpectQuery(regexp.QuoteMeta("SELECT id, user_id, refresh_token_hash, user_agent, ip, created_at, expires_at, revoked_at FROM sessions WHERE refresh_token_hash=$1")).WithArgs(refreshHash).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "refresh_token_hash", "user_agent", "ip", "created_at", "expires_at", "revoked_at"}).AddRow(sessionID, userID, refreshHash, "test-agent", "127.0.0.1", time.Now().Add(-time.Minute), time.Now().Add(time.Hour), sql.NullTime{}))
    mock.ExpectQuery(regexp.QuoteMeta("SELECT id, username, email, password_hash, display_name, bio, avatar_path, is_active, email_verified FROM users WHERE id=$1")).WithArgs(userID).WillReturnRows(userRow)
    mock.ExpectExec(regexp.QuoteMeta("UPDATE sessions SET revoked_at = now() WHERE id=$1")).WithArgs(sessionID).WillReturnResult(sqlmock.NewResult(1, 1))
    mock.ExpectExec(regexp.QuoteMeta("INSERT INTO sessions (user_id, refresh_token_hash, user_agent, ip, expires_at) VALUES ($1,$2,$3,$4,$5)")).WillReturnResult(sqlmock.NewResult(1, 1))

    req := httptest.NewRequest("POST", "/api/v1/auth/refresh", nil)
    req.AddCookie(&http.Cookie{Name: "refresh_token", Value: refreshToken})
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected status 200 got %d body=%s", w.Code, w.Body.String())
    }

    var resp map[string]string
    if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
        t.Fatalf("invalid response json: %v", err)
    }
    if resp["access_token"] == "" {
        t.Fatalf("expected access_token in response")
    }
    if w.Header().Get("Set-Cookie") == "" {
        t.Fatal("expected refresh cookie")
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("sqlmock expectations not met: %v", err)
    }
}

func TestLogoutEndpoint(t *testing.T) {
    server, mock := setupTestServer(t)
    router := server.Router

    refreshToken, refreshHash, err := services.NewRefreshToken()
    if err != nil {
        t.Fatalf("new refresh token error: %v", err)
    }

    mock.ExpectExec(regexp.QuoteMeta("UPDATE sessions SET revoked_at = now() WHERE refresh_token_hash=$1")).WithArgs(refreshHash).WillReturnResult(sqlmock.NewResult(1, 1))

    req := httptest.NewRequest("POST", "/api/v1/auth/logout", nil)
    req.AddCookie(&http.Cookie{Name: "refresh_token", Value: refreshToken})
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusNoContent {
        t.Fatalf("expected status 204 got %d body=%s", w.Code, w.Body.String())
    }
    if w.Header().Get("Set-Cookie") == "" {
        t.Fatal("expected logout cookie cleanup")
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("sqlmock expectations not met: %v", err)
    }
}
