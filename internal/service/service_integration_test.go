//go:build integration

package service_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/stanivanovbg/sidero-fibonacci/internal/service"
)

const anyPort = "127.0.0.1:0"

// start runs the service on free local ports. The returned function stops it and returns the result of Run.
// The service is also stopped at the end of the test, so that it never outlives the test.
func start(t *testing.T, opts service.Options) (*service.Service, func() error) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())

	svc, err := service.New(ctx, opts, zaptest.NewLogger(t))
	require.NoError(t, err)

	errCh := make(chan error, 1)

	go func() {
		errCh <- svc.Run(ctx)
	}()

	stop := sync.OnceValue(func() error {
		cancel()

		select {
		case err := <-errCh:
			return err
		case <-time.After(10 * time.Second):
			return errors.New("service did not stop")
		}
	})

	t.Cleanup(func() {
		assert.NoError(t, stop())
	})

	return svc, stop
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	defer resp.Body.Close() //nolint:errcheck

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, string(body)
}

func TestService(t *testing.T) {
	t.Parallel()

	svc, stop := start(t, service.Options{Addr: anyPort, MetricsAddr: anyPort, MaxN: 100})
	url := "http://" + svc.Addr().String()
	metricsURL := "http://" + svc.MetricsAddr().String()

	status, body := get(t, url+"/fibonacci?n=10")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "[0,1,1,2,3,5,8,13,21,34]\n", body)

	status, body = get(t, url+"/fibonacci?n=-1")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.JSONEq(t, `{"error": "n must not be negative"}`, body)

	status, body = get(t, url+"/fibonacci?n=101")
	assert.Equal(t, http.StatusBadRequest, status)
	assert.JSONEq(t, `{"error": "n must not be greater than 100"}`, body)

	status, _ = get(t, url+"/healthz")
	assert.Equal(t, http.StatusOK, status)

	status, body = get(t, metricsURL+"/metrics")
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `http_request_duration_seconds_count{code="200",route="GET /fibonacci"} 1`)
	assert.Contains(t, body, `http_request_duration_seconds_count{code="400",route="GET /fibonacci"} 2`)
	assert.Contains(t, body, "go_goroutines")

	// The API and the metrics are served on separate ports.
	status, _ = get(t, url+"/metrics")
	assert.Equal(t, http.StatusNotFound, status)

	require.NoError(t, stop())

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url+"/fibonacci?n=1", nil)
	require.NoError(t, err)

	_, err = http.DefaultClient.Do(req) //nolint:bodyclose
	require.Error(t, err)
}

func TestServiceWithoutMetrics(t *testing.T) {
	t.Parallel()

	svc, stop := start(t, service.Options{Addr: anyPort, MaxN: 100})

	assert.Nil(t, svc.MetricsAddr())

	status, _ := get(t, "http://"+svc.Addr().String()+"/healthz")
	assert.Equal(t, http.StatusOK, status)

	require.NoError(t, stop())
}

func TestServiceInvalidOptions(t *testing.T) {
	t.Parallel()

	// The service keeps the port taken while the subtests run.
	svc, _ := start(t, service.Options{Addr: anyPort, MaxN: 100})

	for _, test := range []struct {
		name string
		opts service.Options
	}{
		{name: "negative max n", opts: service.Options{Addr: anyPort, MaxN: -1}},
		{name: "API address in use", opts: service.Options{Addr: svc.Addr().String(), MaxN: 100}},
		{name: "metrics address in use", opts: service.Options{Addr: anyPort, MetricsAddr: svc.Addr().String(), MaxN: 100}},
		{name: "malformed address", opts: service.Options{Addr: "not an address", MaxN: 100}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := service.New(t.Context(), test.opts, zaptest.NewLogger(t))
			require.Error(t, err)
		})
	}
}
