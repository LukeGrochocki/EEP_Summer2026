package services

import (
    "time"

    "github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
    secret string
    ttl    time.Duration
}

func NewJWTService(secret string, ttl time.Duration) *JWTService {
    return &JWTService{secret: secret, ttl: ttl}
}

type AccessClaims struct {
    UserID   string `json:"user_id"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}

func (s *JWTService) GenerateToken(userID, username string) (string, error) {
    claims := AccessClaims{
        UserID:   userID,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.ttl)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(s.secret))
}

func (s *JWTService) ParseToken(tokenString string) (*AccessClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &AccessClaims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(s.secret), nil
    })
    if err != nil {
        return nil, err
    }
    if claims, ok := token.Claims.(*AccessClaims); ok && token.Valid {
        return claims, nil
    }
    return nil, jwt.ErrTokenInvalidClaims
}
