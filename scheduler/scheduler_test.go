package scheduler

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
	"github.com/jmoiron/sqlx"
)

func TestStartInvalidMode(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", "invalid")

	err := Start(context.Background(), nil)
	if err == nil {
		t.Fatal("Start() error = nil, want error")
	}
}

func TestStartContinuousInvalidInterval(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeContinuous)
	t.Setenv("SCHEDULER_INTERVAL", "0")

	err := Start(context.Background(), nil)
	if err == nil {
		t.Fatal("Start() error = nil, want error")
	}
}

func TestStartContinuousNonNumericInterval(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeContinuous)
	t.Setenv("SCHEDULER_INTERVAL", "invalid")

	err := Start(context.Background(), nil)
	if err == nil {
		t.Fatal("Start() error = nil, want error")
	}
}

func TestRunProcessEmptyFolder(t *testing.T) {
	t.Setenv("FOLDER_PATH", t.TempDir())

	if err := runProcess(context.Background(), &app.App{}); err != nil {
		t.Fatalf("runProcess() error = %v", err)
	}
}

func TestRunProcessFolderCheckError(t *testing.T) {
	t.Setenv("FOLDER_PATH", filepath.Join(t.TempDir(), "missing"))

	if err := runProcess(context.Background(), &app.App{}); err == nil {
		t.Fatal("runProcess() error = nil, want error")
	}
}

func TestStartOnceCanceledContext(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeOnce)
	dir := t.TempDir()
	t.Setenv("FOLDER_PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "2026-12-17-10-00-00-001-shop-1.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	rawDB, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err = Start(ctx, &app.App{DB: sqlx.NewDb(rawDB, "sqlmock")})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Start() error = %v, want context.Canceled", err)
	}
}

func TestRunProcessAlreadyRunning(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FOLDER_PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "2026-12-17-10-00-00-001-shop-1.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	err = runProcess(context.Background(), &app.App{DB: sqlx.NewDb(rawDB, "sqlmock")})
	if err == nil {
		t.Fatal("runProcess() error = nil, want error")
	}
	if err.Error() != "process is already processing" {
		t.Fatalf("runProcess() error = %q, want process is already processing", err)
	}
}

func TestRunProcessCheckError(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FOLDER_PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "2026-12-17-10-00-00-001-shop-1.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).WillReturnError(context.DeadlineExceeded)

	err = runProcess(context.Background(), &app.App{DB: sqlx.NewDb(rawDB, "sqlmock")})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("runProcess() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestRunProcessStartProcessingError(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeOnce)
	dir := t.TempDir()
	t.Setenv("FOLDER_PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "2026-12-17-10-00-00-001-shop-1.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO")).
		WillReturnError(errors.New("insert failed"))

	err = Start(context.Background(), &app.App{DB: sqlx.NewDb(rawDB, "sqlmock")})
	if err == nil {
		t.Fatal("Start() error = nil, want error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestRunProcessSuccess(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeOnce)
	t.Setenv("SAVE_BATCH_MAX_ATTEMPTS", "1")
	dir := t.TempDir()
	t.Setenv("FOLDER_PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "2026-12-17-10-00-00-001-shop-1.json"), []byte(`{"shop":"shop-a","user_id":1,"products":[]}`), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO process_runs")).
		WithArgs("process_parsed_products", "processing", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).
		WithArgs("completed", sqlmock.AnyArg(), "Completed", "process_parsed_products", "processing").
		WillReturnResult(sqlmock.NewResult(0, 1))

	shops := []models.Shop{{Id: 1, Code: "shop-a"}}
	err = Start(context.Background(), &app.App{
		DB:    sqlx.NewDb(rawDB, "sqlmock"),
		Shops: &shops,
		User:  &models.User{Id: 1},
	})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
