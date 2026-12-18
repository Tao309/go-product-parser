package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/files"
	"github.com/Tao309/go-product-parser/models"
	"github.com/Tao309/go-product-parser/parsedfile"
	"github.com/Tao309/go-product-parser/process"
)

const (
	modeOnce       = "once"
	modeContinuous = "continuous"
)

func Start(ctx context.Context, application *app.App) error {
	mode, schedulerModeErr := application.Config.SchedulerMode()
	if schedulerModeErr != nil {
		return schedulerModeErr
	}

	switch mode {
	case modeOnce:
		if err := runProcess(ctx, application); err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			log.Println("Run Process failed:", err)
			return err
		}

	case modeContinuous:
		interval, intervalErr := application.Config.SchedulerInterval()
		if intervalErr != nil || interval <= 0 {
			return intervalErr
		}

		ticker := time.NewTicker(time.Duration(interval) * time.Minute)
		defer ticker.Stop()

		for {
			if err := runProcess(ctx, application); err != nil {
				if errors.Is(err, context.Canceled) {
					return err
				}
				log.Println("Run Process failed:", err)
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
			}
		}
	default:
		return fmt.Errorf("invalid SCHEDULER_MODE: %s", mode)
	}

	return nil
}

func runProcess(ctx context.Context, application *app.App) error {
	filesExists, err := files.CheckFilesIsExists()
	if err != nil {
		return err
	}

	if !filesExists {
		log.Println("Folder are empty")
		return nil
	}

	processService := process.NewService(ctx, application.DB)

	processExists, err := processService.IsProcessing()
	if err != nil {
		return err
	}

	if processExists {
		return errors.New("process is already processing")
	}

	if err = processService.StartProcessing(); err != nil {
		return err
	}

	storages := parsedfile.InitStorages(application)
	storages.StartWorkers(ctx)

	defer func() {
		storages.Done()

		jsonData := map[string]any{}
		for _, shopStorage := range storages.Shops {
			counts := map[string]any{}

			if shopStorage.ProcessedCount.Load() > 0 {
				counts["processed"] = shopStorage.ProcessedCount.Load()
			}

			if shopStorage.CreatedCount.Load() > 0 {
				counts["created"] = shopStorage.CreatedCount.Load()
			}

			if shopStorage.UpdatedCount.Load() > 0 {
				counts["updated"] = shopStorage.UpdatedCount.Load()
			}

			if len(counts) == 0 {
				continue
			}

			jsonData[shopStorage.Shop.Code] = counts
		}

		completeMessage := "Completed"

		if len(jsonData) > 0 {
			jsonBytes, jsonErr := json.Marshal(jsonData)
			if jsonErr != nil {
				log.Println("Error while json result:", jsonErr)
				_ = processService.Fail(jsonErr.Error())
				return
			}

			completeMessage = string(jsonBytes)
		}

		if completeErr := processService.Complete(completeMessage); completeErr != nil {
			log.Println("Error while process completing:", completeErr)

			if failErr := processService.Fail(completeErr.Error()); failErr != nil {
				log.Println("Error while process fail:", failErr)
			}
		}
	}()

	parsedFileCh := make(chan models.ParsedFile)
	var wg sync.WaitGroup

	for range 4 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for parsedFile := range parsedFileCh {
				storages.AddProducts(parsedFile.Shop, parsedFile.Products)
			}
		}()
	}

	err = files.ScanFolder(parsedFileCh)
	if err != nil {
		close(parsedFileCh)
		wg.Wait()
		return err
	}

	close(parsedFileCh)
	wg.Wait()

	return nil
}
