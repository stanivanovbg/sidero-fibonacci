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

// version is set at build time.
var version = "dev"

func main() {
	var (
		opts     service.Options
		logLevel string
	)

	flag.StringVar(&opts.Addr, "addr", ":8080", "address the API listens on")
	flag.StringVar(&opts.MetricsAddr, "metrics-addr", ":9090", "address the metrics endpoint listens on, empty to disable")
	flag.IntVar(&opts.MaxN, "max-n", 1000, "largest accepted value of n")
	flag.StringVar(&logLevel, "log-level", "info", "log level: debug, info, warn or error")
	flag.Parse()

	logger, err := newLogger(logLevel)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := run(opts, logger); err != nil {
		logger.Error("service failed", zap.Error(err))
		os.Exit(1)
	}
}

func newLogger(level string) (*zap.Logger, error) {
	parsed, err := zap.ParseAtomicLevel(level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}

	config := zap.NewProductionConfig()
	config.Level = parsed

	return config.Build()
}

func run(opts service.Options, logger *zap.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	svc, err := service.New(ctx, opts, logger)
	if err != nil {
		return err
	}

	logger.Info("starting", zap.String("version", version))

	return svc.Run(ctx)
}
