package files

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/Tao309/go-product-parser/models"
)

const workerCount = 4

type RemoveFile struct {
	path string
}

func ScanFolder(ch chan models.ParsedFile) error {
	files, err := os.ReadDir(folderPath())

	if err != nil {
		return err
	}

	toRemoveFilesCh := make(chan RemoveFile)
	var wg sync.WaitGroup

	for range workerCount {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for toRemoveFilesCh := range toRemoveFilesCh {
				log.Printf("Remove file %s\n", toRemoveFilesCh.path)

				err = os.Remove(toRemoveFilesCh.path)
				if err != nil {
					log.Printf("Error removing file %s\n", toRemoveFilesCh.path)
				}
			}
		}()
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if !IsValidFileName(file.Name()) {
			toRemoveFilesCh <- createRemoveFile(file)
			continue
		}

		bytes, err := os.ReadFile(filepath.Join(folderPath(), file.Name()))

		if err != nil {
			toRemoveFilesCh <- createRemoveFile(file)
			fmt.Printf("Error reading file %s: %s\n", file.Name(), err)
			continue
		}

		var parsedFile models.ParsedFile

		if err := json.Unmarshal(bytes, &parsedFile); err != nil {
			toRemoveFilesCh <- createRemoveFile(file)
			fmt.Printf("Error parsing file %s: %s\n", file.Name(), err)
			continue
		}

		ch <- parsedFile
	}

	close(toRemoveFilesCh)
	wg.Wait()

	return nil
}

func createRemoveFile(file os.DirEntry) RemoveFile {
	return RemoveFile{
		path: filepath.Join(folderPath(), file.Name()),
	}
}

var filePattern = regexp.MustCompile(
	`^\d{4}-\d{2}-\d{2}-\d{2}-\d{2}-\d{2}-\d{3}-[a-z]+-\d+\.json$`,
)

func IsValidFileName(filename string) bool {
	return filePattern.MatchString(filename)
}

func folderPath() string {
	return os.Getenv("PATH")
}
