package repositories

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func TestUserRepositoryGetByTokenHash(t *testing.T) {
	t.Setenv("USER_TOKEN", "secret-token")

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	hash := sha256.Sum256([]byte("secret-token"))
	createdAt := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "name", "email", "created_at"}).
		AddRow(1, "user", "user@example.com", createdAt)
	mock.ExpectQuery(regexp.QuoteMeta("FROM users")).
		WithArgs(hex.EncodeToString(hash[:])).
		WillReturnRows(rows)

	repository := NewUserRepository(sqlx.NewDb(rawDB, "sqlmock"))
	user, err := repository.GetByTokenHash(context.Background())
	if err != nil {
		t.Fatalf("GetByTokenHash() error = %v", err)
	}
	if user.Id != 1 || user.Name != "user" || user.Email != "user@example.com" {
		t.Fatalf("user = %+v", user)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUserRepositoryGetByTokenHashMissingToken(t *testing.T) {
	t.Setenv("USER_TOKEN", "")

	repository := NewUserRepository(nil)
	if _, err := repository.GetByTokenHash(context.Background()); err == nil {
		t.Fatal("GetByTokenHash() error = nil, want error")
	}
}

func TestUserRepositoryGetByTokenHashNotFound(t *testing.T) {
	t.Setenv("USER_TOKEN", "secret-token")

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("FROM users")).WillReturnError(sqlmock.ErrCancelled)

	repository := NewUserRepository(sqlx.NewDb(rawDB, "sqlmock"))
	if _, err := repository.GetByTokenHash(context.Background()); err == nil {
		t.Fatal("GetByTokenHash() error = nil, want error")
	}
}

func TestUserRepositoryNilDBConstructor(t *testing.T) {
	t.Parallel()

	repository := NewUserRepository(nil)
	if repository.DB != nil {
		t.Fatalf("DB = %v, want nil", repository.DB)
	}
}
