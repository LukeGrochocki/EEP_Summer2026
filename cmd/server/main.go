package main

import (
    "database/sql"
    "fmt"
    "github.com/lukegrochocki/eep/internal/api"
    "github.com/lukegrochocki/eep/internal/config"
    "github.com/lukegrochocki/eep/internal/services"
    "log"
    "net/http"
    "os"

    _ "github.com/jackc/pgx/v5/stdlib"
    migrate "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
    cfg := config.LoadFromEnv()

    db, err := sql.Open("pgx", cfg.DatabaseURL)
    if err != nil {
        log.Fatalf("db open: %v", err)
    }
    if err := db.Ping(); err != nil {
        log.Fatalf("db ping: %v", err)
    }

    // run migrations from ./migrations
    m, err := migrate.New("file://./migrations", cfg.DatabaseURL)
    if err != nil {
        log.Printf("migrate init warning: %v", err)
    } else {
        if err := m.Up(); err != nil && err != migrate.ErrNoChange {
            log.Printf("migrate up: %v", err)
        }
    }

    emailSender := &services.MockEmailSender{}
    s := api.NewServer(cfg, db, emailSender)

    addr := fmt.Sprintf(":%s", cfg.Port)
    log.Printf("starting server on %s", addr)
    if err := s.Router.Run(addr); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server: %v", err)
    }

    _ = os.Stdout
}
