package main

import (
	"context"
	"imsdemo/internal/app"
	"imsdemo/internal/platform/config"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	//Load Configuration
	config, err := config.Load()
	if err != nil {
		return
	}
	//build an app
	application, err := app.New(config)
	if err != nil {
		return
	}
	//start app in goroutine
	go func() {
		err := application.Run()
		if err != nil {
			return
		}
	}()
	//listener for os signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	_ = <-quit

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := application.Close(ctx); err != nil {

	} else {

	}

}
