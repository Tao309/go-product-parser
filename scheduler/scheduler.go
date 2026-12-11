package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/files"
	"github.com/Tao309/go-product-parser/models"
	"github.com/Tao309/go-product-parser/parsedfile"
)

const (
	modeOnce       = "once"
	modeContinuous = "continuous"
)

func Start(ctx context.Context, application *app.App) error {
	mode := os.Getenv("SCHEDULER_MODE")

	switch mode {
	case modeOnce:
		if err := runProcess(ctx, application); err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}
			log.Println("Run Process failed:", err)
		}

	case modeContinuous:
		interval, err := strconv.Atoi(os.Getenv("SCHEDULER_INTERVAL"))
		if err != nil || interval <= 0 {
			return fmt.Errorf("invalid SCHEDULER_INTERVAL")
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
	//processService := process.NewService(ctx, application.DB)

	//exists, err := processService.IsPendingOrProcessing()
	//
	//if err != nil {
	//	return err
	//}

	//if exists == true {
	//	return errors.New("process is already processing")
	//}

	//err := processService.StartProcessing()
	//defer func() {
	//	if err = processService.Complete(); err != nil {
	//		log.Println("Error while process completing:", err)
	//
	//		err = processService.Fail(err.Error())
	//		if err != nil {
	//			log.Println("Error while process fail:", err)
	//		}
	//	}
	//}()
	//
	//if err != nil {
	//	return err
	//}

	storages := parsedfile.InitStorages(application)
	defer storages.Done()

	parsedFileCh := make(chan models.ParsedFile)
	var wg sync.WaitGroup

	for range 4 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for parsedFile := range parsedFileCh {
				//fmt.Println("add parsedFile to storage", parsedFile)
				storages.AddProducts(parsedFile.Shop, parsedFile.Products)
			}
		}()
	}

	err := files.ScanFolder(parsedFileCh)
	if err != nil {
		close(parsedFileCh)
		wg.Wait()
		return err
	}

	close(parsedFileCh)
	wg.Wait()

	//fmt.Println("ozon", len(storages.Shops["ozon"].Storage))           // 105 // 1183
	//fmt.Println("libhammer", len(storages.Shops["libhammer"].Storage)) // 59 // 59

	return nil
}
