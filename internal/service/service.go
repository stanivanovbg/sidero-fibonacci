package service

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"

	"github.com/stanivanovbg/sidero-fibonacci/internal/api"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = time.Minute
	shutdownTimeout   = 5 * time.Second
)

type Options struct {
	// Addr is the address the API listens on.
	Addr string
	// MaxN is the largest accepted value of the n parameter.
	MaxN int
}

type Service struct {
	logger   *zap.Logger
	listener net.Listener
	handler  http.Handler
}

// New validates the options and starts listening, so that a wrong configuration fails before Run.
func New(ctx context.Context, opts Options, logger *zap.Logger) (*Service, error) {
	if opts.MaxN < 0 {
		return nil, fmt.Errorf("max n must not be negative, got %d", opts.MaxN)
	}

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(ctx, "tcp", opts.Addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen: %w", err)
	}

	return &Service{
		logger:   logger,
		listener: listener,
		handler:  api.NewHandler(api.Options{MaxN: opts.MaxN}, logger),
	}, nil
}

// Addr returns the address the API listens on.
func (s *Service) Addr() net.Addr {
	return s.listener.Addr()
}

// Run serves requests until the context is canceled, then shuts the server down gracefully.
func (s *Service) Run(ctx context.Context) error {
	server := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	s.logger.Info("listening", zap.Stringer("addr", s.Addr()))

	errCh := make(chan error, 1)

	go func() {
		errCh <- server.Serve(s.listener)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	// The context is already canceled, but requests in flight still get time to finish.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}
