package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Tao309/go-product-parser/bootstrap"
	"github.com/Tao309/go-product-parser/scheduler"
	_ "github.com/go-sql-driver/mysql"
)

const exitCodeSuccess = 0
const exitCodeError = 1

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := bootstrap.Initialize(ctx)
	if err != nil {
		log.Println("Initialization failed:", err)
		return exitCodeError
	}
	defer application.DB.Close()

	if err := scheduler.Start(ctx, application); err != nil {
		if errors.Is(err, context.Canceled) {
			log.Println("Application stopped gracefully")
			return exitCodeSuccess
		}

		log.Println("Application failed:", err)
		return exitCodeError
	}

	log.Println("Application success closed")
	return exitCodeSuccess
}
