package api

import (
    "crypto/sha256"
    "database/sql"
    "encoding/hex"
    "fmt"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/lukegrochocki/eep/internal/repositories"
    "github.com/lukegrochocki/eep/internal/services"
    "github.com/lukegrochocki/eep/internal/models"
    "net/http"
    "time"
)

func (s *Server) handleRegister(c *gin.Context) {
    var req models.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }

    if len(req.Password) < 8 || len(req.Username) < 3 || len(req.Email) < 5 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "validation failed"})
        return
    }

    // check uniqueness via repository
    repo := repositories.NewUserRepository(s.DB)
    exists, err := repo.ExistsByUsernameOrEmail(c.Request.Context(), req.Username, req.Email)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }
    if exists {
        c.JSON(http.StatusConflict, gin.H{"error": "username or email already exists"})
        return
    }

    // hash password
    pwdHash, err := services.HashPassword(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash password"})
        return
    }

    // create user via repository
    userID, err := repo.CreateUser(c.Request.Context(), req.Username, req.Email, pwdHash, req.DisplayName)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
        return
    }

    // create email verification token
    rawToken := uuid.New().String()
    tokHash := sha256.Sum256([]byte(rawToken))
    tokenHex := hex.EncodeToString(tokHash[:])
    expires := time.Now().Add(24 * time.Hour)
    if err := repo.CreateEmailVerification(c.Request.Context(), userID, tokenHex, expires); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create verification"})
        return
    }

    // send verification email (mock)
    verifyURL := fmt.Sprintf("%s/api/v1/auth/verify?token=%s", servicesHostname(c), rawToken)
    body := fmt.Sprintf("Welcome %s! Verify: %s", req.Username, verifyURL)
    if err := s.Email.Send(req.Email, "Verify your account", body); err != nil {
        // log but do not fail creation
    }

    c.JSON(http.StatusCreated, gin.H{"id": userID, "message": "user created, verify email"})
}

func servicesHostname(c *gin.Context) string {
    // simple helper; prefer config.AppHost in production
    scheme := "http"
    if c.Request.TLS != nil {
        scheme = "https"
    }
    return scheme + "://" + c.Request.Host
}

func (s *Server) handleGetUser(c *gin.Context) {
    username := c.Param("username")
    var id uuid.UUID
    var displayName, bio, avatar string
    err := s.DB.QueryRow(`SELECT id, display_name, bio, avatar_path FROM users WHERE username=$1`, username).Scan(&id, &displayName, &bio, &avatar)
    if err != nil {
        if err == sql.ErrNoRows {
            c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"id": id, "username": username, "display_name": displayName, "bio": bio, "avatar": avatar})
}
