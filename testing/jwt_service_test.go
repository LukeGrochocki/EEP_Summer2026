package tests

import (
    "testing"
    "time"

    "github.com/lukegrochocki/eep/internal/services"
)

func TestJWTService_GenerateAndParseToken(t *testing.T) {
    svc := services.NewJWTService("test-secret", time.Minute)
    token, err := svc.GenerateToken("user-id", "testuser")
    if err != nil {
        t.Fatalf("GenerateToken error: %v", err)
    }

    claims, err := svc.ParseToken(token)
    if err != nil {
        t.Fatalf("ParseToken error: %v", err)
    }

    if claims.UserID != "user-id" {
        t.Fatalf("expected user-id, got %s", claims.UserID)
    }
    if claims.Username != "testuser" {
        t.Fatalf("expected username testuser, got %s", claims.Username)
    }
    if claims.ExpiresAt.Time.Before(time.Now()) {
        t.Fatal("token should not be expired")
    }
}
