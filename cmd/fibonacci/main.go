package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/stanivanovbg/sidero-fibonacci/internal/service"
)

func main() {
	var opts service.Options

	flag.StringVar(&opts.Addr, "addr", ":8080", "address the API listens on")
	flag.IntVar(&opts.MaxN, "max-n", 1000, "largest accepted value of n")
	flag.Parse()

	logger, err := zap.NewProduction()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := run(opts, logger); err != nil {
		logger.Error("service failed", zap.Error(err))
		os.Exit(1)
	}
}

func run(opts service.Options, logger *zap.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	svc, err := service.New(ctx, opts, logger)
	if err != nil {
		return err
	}

	return svc.Run(ctx)
}
