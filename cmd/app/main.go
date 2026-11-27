package main

import (
	"context"
	"log"
	"production_service/internal/app"
	"production_service/internal/config"
	"production_service/pkg/logging"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := logging.GetLogger(ctx)

	log.Println("config initializing")
	cfg := config.GetConfig()

	ctx = logging.ContextWithLogger(ctx, logger)

	a, err := app.NewApp(ctx, cfg)
	if err != nil {
		logging.GetLogger(ctx).Fatalln(err)
	}

	logger.Println("Running Application")
	a.Run(ctx)
}
