package services

import (
    "golang.org/x/crypto/bcrypt"
)

func HashPassword(pw string) (string, error) {
    h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
    if err != nil {
        return "", err
    }
    return string(h), nil
}

func CheckPassword(hash, pw string) error {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw))
}
