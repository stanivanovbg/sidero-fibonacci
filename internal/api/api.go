package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"

	"github.com/stanivanovbg/sidero-fibonacci/internal/fibonacci"
)

type Options struct {
	// MaxN is the largest accepted value of the n parameter.
	MaxN int
}

// NewHandler returns the handler serving the API, with its metrics registered in the given registry.
func NewHandler(opts Options, logger *zap.Logger, registry prometheus.Registerer) http.Handler {
	a := &api{
		opts:   opts,
		logger: logger,
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "http_request_duration_seconds",
			Help: "Duration of HTTP requests.",
		}, []string{"route", "code"}),
	}

	registry.MustRegister(a.duration)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /fibonacci", a.fibonacci)
	mux.HandleFunc("GET /healthz", a.health)

	return a.observe(mux)
}

type api struct {
	logger   *zap.Logger
	duration *prometheus.HistogramVec
	opts     Options
}

type errorResponse struct {
	Error string `json:"error"`
}

func (a *api) fibonacci(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()["n"]
	if len(values) != 1 {
		a.badRequest(w, "query parameter n must be specified exactly once")
		return
	}

	n, err := strconv.Atoi(values[0])
	if err != nil {
		a.badRequest(w, fmt.Sprintf("n must be an integer between 0 and %d", a.opts.MaxN))
		return
	}

	if n > a.opts.MaxN {
		a.badRequest(w, fmt.Sprintf("n must not be greater than %d", a.opts.MaxN))
		return
	}

	seq, err := fibonacci.Sequence(n)
	if err != nil {
		// Sequence fails only for a negative n.
		a.badRequest(w, "n must not be negative")
		return
	}

	a.writeJSON(w, http.StatusOK, seq)
}

func (a *api) health(w http.ResponseWriter, _ *http.Request) {
	a.writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *api) badRequest(w http.ResponseWriter, message string) {
	a.writeJSON(w, http.StatusBadRequest, errorResponse{Error: message})
}

func (a *api) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		a.logger.Debug("failed to write response", zap.Error(err))
	}
}
