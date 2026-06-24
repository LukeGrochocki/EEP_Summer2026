package api

import (
    "database/sql"
    "github.com/gin-gonic/gin"
    "github.com/lukegrochocki/eep/internal/services"
    "net/http"
)

type Server struct {
    Router *gin.Engine
    DB     *sql.DB
    Email  services.EmailSender
}

func NewServer(db *sql.DB, email services.EmailSender) *Server {
    r := gin.Default()
    s := &Server{Router: r, DB: db, Email: email}

    v1 := r.Group("/api/v1")
    {
        auth := v1.Group("/auth")
        {
            auth.POST("/register", s.handleRegister)
        }
        users := v1.Group("/users")
        {
            users.GET(":username", s.handleGetUser)
        }
    }

    // basic health
    r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })

    return s
}
