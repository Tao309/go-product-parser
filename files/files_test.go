package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Tao309/go-product-parser/models"
)

func TestIsValidFileName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		filename string
		want     bool
	}{
		{name: "valid name", filename: "2026-12-15-10-30-00-123-shop-42.json", want: true},
		{name: "missing milliseconds", filename: "2026-12-15-10-30-00-shop-42.json", want: false},
		{name: "uppercase shop code", filename: "2026-12-15-10-30-00-123-Shop-42.json", want: false},
		{name: "wrong extension", filename: "2026-12-15-10-30-00-123-shop-42.txt", want: false},
		{name: "extra suffix", filename: "2026-12-15-10-30-00-123-shop-42-backup.json", want: false},
		{name: "empty name", filename: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := IsValidFileName(tt.filename); got != tt.want {
				t.Fatalf("IsValidFileName(%q) = %v, want %v", tt.filename, got, tt.want)
			}
		})
	}
}

func TestScanFolder(t *testing.T) {
	t.Setenv("FOLDER_PATH", t.TempDir())
	dir := os.Getenv("FOLDER_PATH")

	validFile := models.ParsedFile{
		Shop:     "shop",
		UserId:   7,
		Products: []models.ParsedProduct{{ShopProductId: "p1", Price: 100}},
	}
	writeJSON(t, dir, "2026-12-15-10-30-00-123-shop-42.json", validFile)
	writeFile(t, dir, "bad-name.json", []byte("{}"))
	writeFile(t, dir, "2026-12-15-10-30-00-124-shop-43.json", []byte("not json"))
	requireDir(t, dir, "nested")

	ch := make(chan models.ParsedFile)
	gotCh := make(chan models.ParsedFile, 1)

	go func() {
		for parsedFile := range ch {
			gotCh <- parsedFile
		}
		close(gotCh)
	}()

	if err := ScanFolder(ch); err != nil {
		t.Fatalf("ScanFolder() error = %v", err)
	}
	close(ch)

	got, ok := <-gotCh
	if !ok {
		t.Fatal("ScanFolder() did not send parsed file")
	}
	if got.Shop != validFile.Shop || got.UserId != validFile.UserId || len(got.Products) != 1 {
		t.Fatalf("ScanFolder() got = %+v, want %+v", got, validFile)
	}
	if got.Products[0] != validFile.Products[0] {
		t.Fatalf("ScanFolder() product = %+v, want %+v", got.Products[0], validFile.Products[0])
	}

	if _, ok := <-gotCh; ok {
		t.Fatal("ScanFolder() sent more than one parsed file")
	}

	waitFor(t, func() bool {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return false
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				return false
			}
		}
		return true
	})
}

func TestScanFolderMissingDirectory(t *testing.T) {
	t.Setenv("FOLDER_PATH", filepath.Join(t.TempDir(), "missing"))

	if err := ScanFolder(make(chan models.ParsedFile)); err == nil {
		t.Fatal("ScanFolder() error = nil, want error")
	}
}

func writeJSON(t *testing.T, dir, name string, value any) {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	writeFile(t, dir, name, data)
}

func writeFile(t *testing.T, dir, name string, data []byte) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
}

func requireDir(t *testing.T, dir, name string) {
	t.Helper()

	if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
		t.Fatalf("os.Mkdir() error = %v", err)
	}
}

func waitFor(t *testing.T, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("condition was not met before timeout")
}
