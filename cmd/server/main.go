package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/soladxy/oyasumi/internal/bootstrap"
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := logger.Init(cfg.Log.Level); err != nil {
		return err
	}

	app, err := bootstrap.Build(cfg)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return app.Run(ctx)
}
