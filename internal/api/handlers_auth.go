package api

import (
    "crypto/sha256"
    "database/sql"
    "encoding/hex"
    "fmt"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/lukegrochocki/eep/internal/models"
    "github.com/lukegrochocki/eep/internal/repositories"
    "github.com/lukegrochocki/eep/internal/services"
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

    pwdHash, err := services.HashPassword(req.Password)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash password"})
        return
    }

    userID, err := repo.CreateUser(c.Request.Context(), req.Username, req.Email, pwdHash, req.DisplayName)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
        return
    }

    rawToken := uuid.New().String()
    tokHash := sha256.Sum256([]byte(rawToken))
    tokenHex := hex.EncodeToString(tokHash[:])
    expires := time.Now().Add(24 * time.Hour)
    if err := repo.CreateEmailVerification(c.Request.Context(), userID, tokenHex, expires); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create verification"})
        return
    }

    verifyURL := fmt.Sprintf("%s/api/v1/auth/verify?token=%s", servicesHostname(c), rawToken)
    body := fmt.Sprintf("Welcome %s! Verify: %s", req.Username, verifyURL)
    if err := s.Email.Send(req.Email, "Verify your account", body); err != nil {
        // log but do not fail creation
    }

    c.JSON(http.StatusCreated, gin.H{"id": userID, "message": "user created, verify email"})
}

func (s *Server) handleVerifyEmail(c *gin.Context) {
    token := c.Query("token")
    if token == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "missing token"})
        return
    }

    tokenHash := sha256.Sum256([]byte(token))
    repo := repositories.NewUserRepository(s.DB)

    verification, err := repo.FindEmailVerificationByTokenHash(c.Request.Context(), hex.EncodeToString(tokenHash[:]))
    if err != nil {
        if err == sql.ErrNoRows {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid token"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    if verification.UsedAt.Valid || verification.ExpiresAt.Before(time.Now()) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "token expired or already used"})
        return
    }

    if err := repo.VerifyEmail(c.Request.Context(), verification.UserID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not verify email"})
        return
    }

    if err := repo.MarkVerificationUsed(c.Request.Context(), verification.ID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not mark verification"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "email verified"})
}

func (s *Server) handleLogin(c *gin.Context) {
    var req models.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }

    repo := repositories.NewUserRepository(s.DB)
    user, err := repo.FindUserByEmail(c.Request.Context(), req.Email)
    if err != nil {
        if err == sql.ErrNoRows {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    if err := services.CheckPassword(user.PasswordHash, req.Password); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }

    if !user.EmailVerified || !user.IsActive {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "account not verified or inactive"})
        return
    }

    jwtSvc := services.NewJWTService(s.Config.JWTSecret, s.Config.AccessTokenTTL)
    accessToken, err := jwtSvc.GenerateToken(user.ID.String(), user.Username)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
        return
    }

    refreshToken, refreshHash, err := services.NewRefreshToken()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create refresh token"})
        return
    }

    sessionRepo := repositories.NewSessionRepository(s.DB)
    if err := sessionRepo.CreateSession(c.Request.Context(), user.ID, refreshHash, c.Request.UserAgent(), c.ClientIP(), s.Config.RefreshTokenTTL); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
        return
    }

    http.SetCookie(c.Writer, &http.Cookie{
        Name:     "refresh_token",
        Value:    refreshToken,
        Path:     "/",
        HttpOnly: true,
        Secure:   false,
        SameSite: http.SameSiteLaxMode,
        MaxAge:   int(s.Config.RefreshTokenTTL.Seconds()),
    })

    c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

func (s *Server) handleRefresh(c *gin.Context) {
    cookie, err := c.Request.Cookie("refresh_token")
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "missing refresh token"})
        return
    }

    sessionRepo := repositories.NewSessionRepository(s.DB)
    session, err := sessionRepo.FindByTokenHash(c.Request.Context(), services.HashToken(cookie.Value))
    if err != nil {
        if err == sql.ErrNoRows {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    if session.IsRevoked() || session.ExpiresAt.Before(time.Now()) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "session expired"})
        return
    }

    userRepo := repositories.NewUserRepository(s.DB)
    user, err := userRepo.FindUserByID(c.Request.Context(), session.UserID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    jwtSvc := services.NewJWTService(s.Config.JWTSecret, s.Config.AccessTokenTTL)
    accessToken, err := jwtSvc.GenerateToken(user.ID.String(), user.Username)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
        return
    }

    if err := sessionRepo.RevokeSession(c.Request.Context(), session.ID); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not rotate session"})
        return
    }

    refreshToken, refreshHash, err := services.NewRefreshToken()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create refresh token"})
        return
    }

    if err := sessionRepo.CreateSession(c.Request.Context(), user.ID, refreshHash, c.Request.UserAgent(), c.ClientIP(), s.Config.RefreshTokenTTL); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create session"})
        return
    }

    http.SetCookie(c.Writer, &http.Cookie{
        Name:     "refresh_token",
        Value:    refreshToken,
        Path:     "/",
        HttpOnly: true,
        Secure:   false,
        SameSite: http.SameSiteLaxMode,
        MaxAge:   int(s.Config.RefreshTokenTTL.Seconds()),
    })

    c.JSON(http.StatusOK, gin.H{"access_token": accessToken})
}

func (s *Server) handleLogout(c *gin.Context) {
    cookie, err := c.Request.Cookie("refresh_token")
    if err != nil {
        c.Status(http.StatusNoContent)
        return
    }

    sessionRepo := repositories.NewSessionRepository(s.DB)
    if err := sessionRepo.RevokeByTokenHash(c.Request.Context(), services.HashToken(cookie.Value)); err != nil && err != sql.ErrNoRows {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "could not revoke session"})
        return
    }

    http.SetCookie(c.Writer, &http.Cookie{
        Name:     "refresh_token",
        Value:    "",
        Path:     "/",
        HttpOnly: true,
        Secure:   false,
        MaxAge:   -1,
        SameSite: http.SameSiteLaxMode,
    })

    c.Status(http.StatusNoContent)
}

func servicesHostname(c *gin.Context) string {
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
