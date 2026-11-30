package service

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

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
	// MetricsAddr is the address the metrics endpoint listens on. Metrics are not served if it is empty.
	MetricsAddr string
	// MaxN is the largest accepted value of the n parameter.
	MaxN int
}

// Service is the API server together with the optional metrics server.
type Service struct {
	logger  *zap.Logger
	api     *server
	metrics *server
}

type server struct {
	listener net.Listener
	handler  http.Handler
}

// New validates the options and starts listening, so that a wrong configuration fails before Run.
func New(ctx context.Context, opts Options, logger *zap.Logger) (*Service, error) {
	if opts.MaxN < 0 {
		return nil, fmt.Errorf("max n must not be negative, got %d", opts.MaxN)
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	var listenConfig net.ListenConfig

	apiListener, err := listenConfig.Listen(ctx, "tcp", opts.Addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen for the API: %w", err)
	}

	s := &Service{
		logger: logger,
		api: &server{
			listener: apiListener,
			handler:  api.NewHandler(api.Options{MaxN: opts.MaxN}, logger, registry),
		},
	}

	if opts.MetricsAddr == "" {
		return s, nil
	}

	metricsListener, err := listenConfig.Listen(ctx, "tcp", opts.MetricsAddr)
	if err != nil {
		_ = apiListener.Close()

		return nil, fmt.Errorf("failed to listen for metrics: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))

	s.metrics = &server{
		listener: metricsListener,
		handler:  mux,
	}

	return s, nil
}

// Addr returns the address the API listens on.
func (s *Service) Addr() net.Addr {
	return s.api.listener.Addr()
}

// MetricsAddr returns the address the metrics endpoint listens on, or nil if metrics are disabled.
func (s *Service) MetricsAddr() net.Addr {
	if s.metrics == nil {
		return nil
	}

	return s.metrics.listener.Addr()
}

// Run serves requests until the context is canceled or one of the servers fails,
// then shuts the servers down gracefully.
func (s *Service) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	s.logger.Info("API server listening", zap.Stringer("addr", s.Addr()))

	eg.Go(func() error {
		return s.api.run(ctx)
	})

	if s.metrics != nil {
		s.logger.Info("metrics server listening", zap.Stringer("addr", s.MetricsAddr()))

		eg.Go(func() error {
			return s.metrics.run(ctx)
		})
	}

	return eg.Wait()
}

func (s *server) run(ctx context.Context) error {
	srv := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	errCh := make(chan error, 1)

	go func() {
		errCh <- srv.Serve(s.listener)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	// The context is already canceled, but requests in flight still get time to finish.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	return srv.Shutdown(shutdownCtx)
}
