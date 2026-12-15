package repositories

import (
	"context"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

func newProductRepository(t *testing.T) (*ProductRepository, sqlmock.Sqlmock) {
	t.Helper()

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	t.Cleanup(func() { _ = rawDB.Close() })

	return &ProductRepository{
		DB:   sqlx.NewDb(rawDB, "sqlmock"),
		User: &models.User{Id: 5},
	}, mock
}

func TestNewProductRepository(t *testing.T) {
	t.Parallel()

	application := &app.App{User: &models.User{Id: 9}}
	repository := NewProductRepository(application)

	if repository.User != application.User {
		t.Fatalf("User = %+v, want %+v", repository.User, application.User)
	}
}

func TestMapProducts(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	shop := &models.Shop{Id: 3, Code: "shop-a"}
	minPrice := int64(50)

	rows := sqlmock.NewRows([]string{"id", "shop_product_id", "min_price"}).
		AddRow(1, "p1", minPrice).
		AddRow(2, "p2", nil)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, shop_product_id, min_price")).
		WithArgs(shop.Id, "p1", "p2").
		WillReturnRows(rows)

	got, err := repository.MapProducts(context.Background(), shop, []string{"p1", "p2"})
	if err != nil {
		t.Fatalf("MapProducts() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(MapProducts()) = %d, want 2", len(got))
	}
	p1 := got["p1"]
	p2 := got["p2"]
	if p1.ID != 1 || p1.GetMinPrice() != 50 {
		t.Fatalf("MapProducts()[p1] = %+v", p1)
	}
	if p2.GetMinPrice() != 0 {
		t.Fatalf("MapProducts()[p2].GetMinPrice() = %d, want 0", p2.GetMinPrice())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMapProductsEmptyIDs(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)

	got, err := repository.MapProducts(context.Background(), &models.Shop{}, nil)
	if err != nil {
		t.Fatalf("MapProducts() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("len(MapProducts()) = %d, want 0", len(got))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestMapProductsError(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, shop_product_id, min_price")).
		WillReturnError(context.DeadlineExceeded)

	if _, err := repository.MapProducts(context.Background(), &models.Shop{Id: 1}, []string{"p1"}); err == nil {
		t.Fatal("MapProducts() error = nil, want error")
	}
}

func TestCreateProductPrices(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	items := []ProductItem{{ShopProductID: "p1", Price: 100}, {ShopProductID: "missing", Price: 200}}
	batch := ProductBatch{
		Ctx:          context.Background(),
		ProductItems: &items,
		MapProducts:  MapProduct{"p1": {ID: 42}},
		NowTime:      now,
	}

	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO product_prices (product_id, user_id, price, date)")).
		WithArgs(42, int64(5), int64(100), now).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repository.CreateProductPrices(batch); err != nil {
		t.Fatalf("CreateProductPrices() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreateProducts(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	shop := &models.Shop{Id: 3, Code: "shop-a"}
	items := []ProductItem{{ShopProductID: "p1", Price: 100}}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO products (shop_product_id, shop_id, user_created_id, is_parsed, min_price, min_price_date)")).
		WithArgs("p1", int64(3), int64(5), int64(100), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, shop_product_id, min_price")).
		WithArgs(shop.Id, "p1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "shop_product_id", "min_price"}).AddRow(1, "p1", 100))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO product_prices (product_id, user_id, price, date)")).
		WithArgs(1, int64(5), int64(100), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	rows, err := repository.CreateProducts(ProductBatch{
		Ctx:          context.Background(),
		Shop:         shop,
		ProductItems: &items,
		NowTime:      now,
	})
	if err != nil {
		t.Fatalf("CreateProducts() error = %v", err)
	}
	if rows != 1 {
		t.Fatalf("CreateProducts() = %d, want 1", rows)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreateProductsEmptyItems(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	items := []ProductItem{}

	rows, err := repository.CreateProducts(ProductBatch{ProductItems: &items})
	if err != nil {
		t.Fatalf("CreateProducts() error = %v", err)
	}
	if rows != 0 {
		t.Fatalf("CreateProducts() = %d, want 0", rows)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUpdateProducts(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	shop := &models.Shop{Id: 3}
	items := []ProductItem{{ShopProductID: "p1", Price: 80}}

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE products p JOIN").
		WithArgs(int64(3), "p1", int64(80), now).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO product_prices (product_id, user_id, price, date)")).
		WithArgs(1, int64(5), int64(80), now).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	rows, err := repository.UpdateProducts(ProductBatch{
		Ctx:          context.Background(),
		Shop:         shop,
		ProductItems: &items,
		MapProducts:  MapProduct{"p1": {ID: 1}},
		NowTime:      now,
	})
	if err != nil {
		t.Fatalf("UpdateProducts() error = %v", err)
	}
	if rows != 1 {
		t.Fatalf("UpdateProducts() = %d, want 1", rows)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestUpdateProductsEmptyItems(t *testing.T) {
	t.Parallel()

	repository, mock := newProductRepository(t)
	items := []ProductItem{}

	rows, err := repository.UpdateProducts(ProductBatch{ProductItems: &items})
	if err != nil {
		t.Fatalf("UpdateProducts() error = %v", err)
	}
	if rows != 0 {
		t.Fatalf("UpdateProducts() = %d, want 0", rows)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
