package process

import (
	"context"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func newService(t *testing.T) (*Service, sqlmock.Sqlmock) {
	t.Helper()

	rawDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	t.Cleanup(func() { _ = rawDB.Close() })

	return NewService(context.Background(), sqlx.NewDb(rawDB, "sqlmock")), mock
}

func TestIsProcessing(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	rows := sqlmock.NewRows([]string{"exists"}).AddRow(true)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).
		WithArgs(operationName, StatusProcessing).
		WillReturnRows(rows)

	got, err := service.IsProcessing()
	if err != nil {
		t.Fatalf("IsProcessing() error = %v", err)
	}
	if !got {
		t.Fatal("IsProcessing() = false, want true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestIsProcessingFalse(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	got, err := service.IsProcessing()
	if err != nil {
		t.Fatalf("IsProcessing() error = %v", err)
	}
	if got {
		t.Fatal("IsProcessing() = true, want false")
	}
}

func TestIsProcessingError(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(")).WillReturnError(context.Canceled)

	got, err := service.IsProcessing()
	if err == nil {
		t.Fatal("IsProcessing() error = nil, want error")
	}
	if got {
		t.Fatal("IsProcessing() = true, want false on error")
	}
}

func TestStartProcessing(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO")).
		WithArgs(operationName, StatusProcessing, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := service.StartProcessing(); err != nil {
		t.Fatalf("StartProcessing() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestStartProcessingError(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO")).WillReturnError(context.Canceled)

	if err := service.StartProcessing(); err == nil {
		t.Fatal("StartProcessing() error = nil, want error")
	}
}

func TestComplete(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).
		WithArgs(StatusCompleted, sqlmock.AnyArg(), nil, operationName, StatusProcessing).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := service.Complete(""); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCompleteWithComment(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).
		WithArgs(StatusCompleted, sqlmock.AnyArg(), "done", operationName, StatusProcessing).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := service.Complete("done"); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCompleteError(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).WillReturnError(context.Canceled)

	if err := service.Complete(""); err == nil {
		t.Fatal("Complete() error = nil, want error")
	}
}

func TestFail(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).
		WithArgs(StatusFailed, sqlmock.AnyArg(), "reason", operationName, StatusProcessing).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := service.Fail("reason"); err != nil {
		t.Fatalf("Fail() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestFailError(t *testing.T) {
	t.Parallel()

	service, mock := newService(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).WillReturnError(context.Canceled)

	if err := service.Fail("reason"); err == nil {
		t.Fatal("Fail() error = nil, want error")
	}
}

func TestNewServiceStoresContextAndDB(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	service := NewService(ctx, nil)
	if service.ctx != ctx {
		t.Fatal("NewService() did not store context")
	}
	if service.db != nil {
		t.Fatal("NewService() did not store nil DB")
	}
}
