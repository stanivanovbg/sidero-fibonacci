package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest"
	"go.uber.org/zap/zaptest/observer"

	"github.com/stanivanovbg/sidero-fibonacci/internal/api"
)

func TestRequestID(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		sent string
		kept bool
	}{
		{name: "not sent", sent: "", kept: false},
		{name: "valid", sent: "abc-DEF_123", kept: true},
		{name: "longest allowed", sent: strings.Repeat("a", 64), kept: true},
		{name: "too long", sent: strings.Repeat("a", 65), kept: false},
		{name: "unsafe characters", sent: `id" injected="true`, kept: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			handler := api.NewHandler(api.Options{MaxN: maxN}, zaptest.NewLogger(t), prometheus.NewRegistry())

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fibonacci?n=1", nil)
			if test.sent != "" {
				req.Header.Set("X-Request-ID", test.sent)
			}

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			id := rec.Header().Get("X-Request-ID")
			require.NotEmpty(t, id)

			if test.kept {
				assert.Equal(t, test.sent, id)
			} else {
				assert.NotEqual(t, test.sent, id)
			}
		})
	}
}

// TestRequestLog checks that each request is logged once, with the same ID the client receives.
func TestRequestLog(t *testing.T) {
	t.Parallel()

	core, logs := observer.New(zap.InfoLevel)
	handler := api.NewHandler(api.Options{MaxN: maxN}, zap.New(core), prometheus.NewRegistry())

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/fibonacci?n=-1", nil))

	require.Equal(t, 1, logs.Len())

	fields := logs.All()[0].ContextMap()
	assert.Equal(t, rec.Header().Get("X-Request-ID"), fields["request_id"])
	assert.Equal(t, http.MethodGet, fields["method"])
	assert.Equal(t, "/fibonacci", fields["path"])
	assert.EqualValues(t, http.StatusBadRequest, fields["status"])
	assert.Contains(t, fields, "duration")
}

// TestMetrics checks that requests are counted by route and status code, and that
// paths chosen by the client do not create new time series.
func TestMetrics(t *testing.T) {
	t.Parallel()

	registry := prometheus.NewRegistry()
	handler := api.NewHandler(api.Options{MaxN: maxN}, zaptest.NewLogger(t), registry)

	for _, target := range []string{"/fibonacci?n=1", "/fibonacci?n=2", "/fibonacci?n=-1", "/a", "/b", "/c"} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	}

	families, err := registry.Gather()
	require.NoError(t, err)
	require.Len(t, families, 1)
	require.Equal(t, "http_request_duration_seconds", families[0].GetName())

	counts := map[string]uint64{}

	for _, metric := range families[0].GetMetric() {
		labels := map[string]string{}

		for _, label := range metric.GetLabel() {
			labels[label.GetName()] = label.GetValue()
		}

		counts[labels["route"]+" "+labels["code"]] = metric.GetHistogram().GetSampleCount()
	}

	assert.Equal(t, map[string]uint64{
		"GET /fibonacci 200": 2,
		"GET /fibonacci 400": 1,
		"unmatched 404":      3,
	}, counts)

	assert.Equal(t, 3, testutil.CollectAndCount(registry))
}
