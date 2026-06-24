package repositories

import (
    "context"
    "database/sql"
    "regexp"
    "testing"
    "time"

    "github.com/DATA-DOG/go-sqlmock"
    "github.com/google/uuid"
)

func TestExistsByUsernameOrEmail_NotFound(t *testing.T) {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("failed to open sqlmock: %v", err)
    }
    defer db.Close()

    repo := NewUserRepository(db)

    mock.ExpectQuery(regexp.QuoteMeta("SELECT 1 FROM users WHERE username=$1 OR email=$2 LIMIT 1")).WithArgs("u","e").WillReturnError(sql.ErrNoRows)

    ok, err := repo.ExistsByUsernameOrEmail(context.Background(), "u", "e")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if ok {
        t.Fatalf("expected not found")
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("unmet expectations: %v", err)
    }
}

func TestCreateUser_Success(t *testing.T) {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("failed to open sqlmock: %v", err)
    }
    defer db.Close()

    repo := NewUserRepository(db)

    id := uuid.New()
    rows := sqlmock.NewRows([]string{"id"}).AddRow(id)
    mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO users (username, email, password_hash, display_name) VALUES ($1,$2,$3,$4) RETURNING id")).WithArgs("u","e","ph","dn").WillReturnRows(rows)

    got, err := repo.CreateUser(context.Background(), "u", "e", "ph", "dn")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if got != id {
        t.Fatalf("expected id %v got %v", id, got)
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("unmet expectations: %v", err)
    }
}

func TestCreateEmailVerification_Success(t *testing.T) {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("failed to open sqlmock: %v", err)
    }
    defer db.Close()

    repo := NewUserRepository(db)

    uid := uuid.New()
    mock.ExpectExec(regexp.QuoteMeta("INSERT INTO email_verifications (user_id, token_hash, expires_at) VALUES ($1,$2,$3)")).WithArgs(uid, "th", sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(1,1))

    err = repo.CreateEmailVerification(context.Background(), uid, "th", time.Now().Add(time.Hour))
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("unmet expectations: %v", err)
    }
}
