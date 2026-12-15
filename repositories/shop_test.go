package repositories

import (
	"context"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

func TestShopRepositoryGetAll(t *testing.T) {
	t.Parallel()

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	createdAt := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	rows := sqlmock.NewRows([]string{"id", "code", "domain", "url", "created_at"}).
		AddRow(1, "shop-a", "example.com", "https://example.com", createdAt).
		AddRow(2, "shop-b", "example.org", nil, createdAt)
	mock.ExpectQuery(regexp.QuoteMeta("FROM shops")).WillReturnRows(rows)

	repository := NewShopRepository(sqlx.NewDb(rawDB, "sqlmock"))
	shops, err := repository.GetAll(context.Background())
	if err != nil {
		t.Fatalf("GetAll() error = %v", err)
	}
	if len(shops) != 2 {
		t.Fatalf("len(GetAll()) = %d, want 2", len(shops))
	}
	if shops[0].Id != 1 || shops[0].Code != "shop-a" || shops[0].Url.String != "https://example.com" {
		t.Fatalf("shops[0] = %+v", shops[0])
	}
	if shops[1].Url.Valid {
		t.Fatalf("shops[1].Url = %+v, want invalid", shops[1].Url)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestShopRepositoryGetAllError(t *testing.T) {
	t.Parallel()

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("FROM shops")).WillReturnError(context.Canceled)

	repository := NewShopRepository(sqlx.NewDb(rawDB, "sqlmock"))
	if _, err := repository.GetAll(context.Background()); err == nil {
		t.Fatal("GetAll() error = nil, want error")
	}
}

func TestShopRepositoryNilDB(t *testing.T) {
	t.Parallel()

	repository := NewShopRepository(nil)
	if repository.DB != nil {
		t.Fatalf("DB = %v, want nil", repository.DB)
	}
}

var _ = models.ShopTable
