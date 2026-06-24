package services

import (
    "crypto/sha256"
    "crypto/rand"
    "encoding/base64"
)

func NewRefreshToken() (string, string, error) {
    raw := make([]byte, 32)
    if _, err := rand.Read(raw); err != nil {
        return "", "", err
    }
    token := base64.RawURLEncoding.EncodeToString(raw)
    hash := HashToken(token)
    return token, hash, nil
}

func HashToken(token string) string {
    hashed := sha256.Sum256([]byte(token))
    return base64.RawURLEncoding.EncodeToString(hashed[:])
}
