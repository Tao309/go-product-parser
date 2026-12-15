package scheduler

import (
	"context"
	"errors"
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

func TestStartOnceCanceledContext(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeOnce)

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

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer rawDB.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO")).
		WillReturnError(errors.New("insert failed"))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = Start(context.Background(), &app.App{DB: sqlx.NewDb(rawDB, "sqlmock")})
	if err == nil {
		t.Fatal("Start() error = nil, want error")
	}
}

func TestRunProcessSuccess(t *testing.T) {
	t.Setenv("SCHEDULER_MODE", modeOnce)
	t.Setenv("SAVE_BATCH_MAX_ATTEMPTS", "1")
	t.Setenv("FOLDER_PATH", t.TempDir())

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
		WithArgs("completed", sqlmock.AnyArg(), "process_parsed_products").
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
