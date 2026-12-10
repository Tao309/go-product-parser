package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/Tao309/go-product-parser/app"
	"github.com/Tao309/go-product-parser/models"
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
	fmt.Println("run process ...")

	return nil
}

func shopLog(shop *models.Shop, message string, args ...any) {
	log.Printf("["+shop.Code+"] "+message, args...)
}
