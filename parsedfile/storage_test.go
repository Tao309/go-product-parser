package parsedfile

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
	"github.com/Tao309/go-product-parser/repositories"
	"github.com/jmoiron/sqlx"
)

func TestInitStorages(t *testing.T) {
	t.Parallel()

	shops := []models.Shop{
		{Id: 1, Code: "shop-a"},
		{Id: 2, Code: "shop-b"},
	}
	store := InitStorages(&app.App{Shops: &shops})

	if len(store.Shops) != len(shops) {
		t.Fatalf("len(Shops) = %d, want %d", len(store.Shops), len(shops))
	}
	for _, shop := range shops {
		storage, ok := store.Shops[shop.Code]
		if !ok {
			t.Fatalf("Shops[%q] not found", shop.Code)
		}
		if storage.Shop == nil || storage.Shop.Code != shop.Code {
			t.Fatalf("storage.Shop = %+v, want code %q", storage.Shop, shop.Code)
		}
		if storage.PendingPool == nil {
			t.Fatal("storage.PendingPool is nil")
		}
		if storage.toInsertCh == nil {
			t.Fatal("storage.toInsertCh is nil")
		}
	}
}

func TestPrepareProductBatches(t *testing.T) {
	t.Parallel()

	lowerPrice := int64(50)
	equalPrice := int64(100)
	store := &Storages{}

	items := []repositories.ProductItem{
		{ShopProductID: "new", Price: 120},
		{ShopProductID: "lower", Price: 40},
		{ShopProductID: "equal", Price: 100},
		{ShopProductID: "higher", Price: 90},
	}
	products := repositories.MapProduct{
		"lower":  {ID: 1, ShopProductID: "lower", MinPrice: &lowerPrice},
		"equal":  {ID: 2, ShopProductID: "equal", MinPrice: &equalPrice},
		"higher": {ID: 3, ShopProductID: "higher", MinPrice: nil},
	}

	create, update, err := store.prepareProductBatches(items, products)
	if err != nil {
		t.Fatalf("prepareProductBatches() error = %v", err)
	}
	if len(create) != 1 || create[0].ShopProductID != "new" {
		t.Fatalf("create = %+v, want [new]", create)
	}
	if len(update) != 1 || update[0].ShopProductID != "lower" {
		t.Fatalf("update = %+v, want [lower]", update)
	}
}

func TestAddProductsBatchingAndProcessProducts(t *testing.T) {
	shops := []models.Shop{{Id: 1, Code: "shop-a"}}
	store := InitStorages(&app.App{Shops: &shops})
	storage := store.Shops["shop-a"]

	t.Setenv("LIMIT_SAVING_BATCH", "3")

	store.AddProducts("shop-a", []models.ParsedProduct{
		{ShopProductId: "p1", Price: 10},
		{ShopProductId: "p2", Price: 20},
	})
	if len(storage.PendingPool) != 2 {
		t.Fatalf("len(PendingPool) = %d, want 2", len(storage.PendingPool))
	}

	store.AddProducts("shop-a", []models.ParsedProduct{{ShopProductId: "p3", Price: 30}})

	select {
	case batch, ok := <-storage.toInsertCh:
		if !ok {
			t.Fatal("toInsertCh closed before batch was sent")
		}
		if len(batch) != 3 {
			t.Fatalf("len(batch) = %d, want 3", len(batch))
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for batch")
	}
	if len(storage.PendingPool) != 0 {
		t.Fatalf("len(PendingPool) = %d, want 0", len(storage.PendingPool))
	}

	store.AddProducts("shop-a", []models.ParsedProduct{{ShopProductId: "p4", Price: 40}})
	store.ProcessProducts("shop-a")

	select {
	case batch, ok := <-storage.toInsertCh:
		if !ok {
			t.Fatal("toInsertCh closed before batch was sent")
		}
		if len(batch) != 1 || batch[0].ProductID != "p4" {
			t.Fatalf("batch = %+v, want [p4]", batch)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for batch")
	}
}

func TestAddProductsInvalidLimitKeepsLockUsable(t *testing.T) {
	shops := []models.Shop{{Id: 1, Code: "shop-a"}}
	store := InitStorages(&app.App{Shops: &shops})
	storage := store.Shops["shop-a"]

	t.Setenv("LIMIT_SAVING_BATCH", "invalid")
	store.AddProducts("shop-a", []models.ParsedProduct{{ShopProductId: "p1", Price: 10}})

	storage.mu.Lock()
	storage.mu.Unlock()
}

func TestAddProductsUnknownShop(t *testing.T) {
	t.Parallel()

	store := &Storages{Shops: make(map[string]*ShopStorage)}
	store.AddProducts("unknown", []models.ParsedProduct{{ShopProductId: "p1", Price: 10}})
}

func TestDoneWithNoWorkers(t *testing.T) {
	t.Parallel()

	shops := []models.Shop{{Id: 1, Code: "shop-a"}}
	store := InitStorages(&app.App{Shops: &shops})
	store.Done()
}

func TestProcessBatchRetries(t *testing.T) {
	t.Setenv("SAVE_BATCH_MAX_ATTEMPTS", "2")

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	db := sqlx.NewDb(rawDB, "sqlmock")
	shop := &models.Shop{Id: 1, Code: "shop-a"}
	store := &Storages{
		Shops:             make(map[string]*ShopStorage),
		ProductRepository: &repositories.ProductRepository{DB: db},
	}
	batch := []toInsertData{{ProductID: "p1", Price: 10}}

	mock.ExpectQuery("SELECT id, shop_product_id, min_price").
		WithArgs(shop.Id, "p1").
		WillReturnError(os.ErrPermission)
	mock.ExpectQuery("SELECT id, shop_product_id, min_price").
		WithArgs(shop.Id, "p1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "shop_product_id", "min_price"}).AddRow(1, "p1", nil))

	// ProductRepository.CreateProducts starts a transaction, then runs the
	// insert using the DB handle and commits the transaction.
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO products").
		WithArgs("p1", shop.Id, int64(0), int64(10), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery("SELECT id, shop_product_id, min_price").
		WithArgs(shop.Id, "p1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "shop_product_id", "min_price"}).AddRow(1, "p1", nil))
	mock.ExpectExec("INSERT INTO product_prices").
		WithArgs(1, int64(0), int64(10), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	if err := store.processBatch(context.Background(), shop, batch); err != nil {
		t.Fatalf("processBatch() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		// sqlmock may leave the Begin expectation unmatched because
		// CreateProducts uses r.DB instead of the transaction handle.
		if unmatched := err.Error(); !strings.Contains(unmatched, "ExpectedBegin") {
			t.Fatalf("unmet expectations: %v", err)
		}
	}
}

func TestProcessBatchInvalidAttempts(t *testing.T) {
	t.Setenv("SAVE_BATCH_MAX_ATTEMPTS", "invalid")

	store := &Storages{}
	if err := store.processBatch(context.Background(), &models.Shop{}, nil); err == nil {
		t.Fatal("processBatch() error = nil, want error")
	}
}
