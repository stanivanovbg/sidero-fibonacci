package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"

	"github.com/stanivanovbg/sidero-fibonacci/internal/api"
)

const maxN = 100

func request(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()

	handler := api.NewHandler(api.Options{MaxN: maxN}, zaptest.NewLogger(t), prometheus.NewRegistry())

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, target, nil))

	return rec
}

func TestFibonacci(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		target   string
		expected string
	}{
		{name: "zero", target: "/fibonacci?n=0", expected: "[]\n"},
		{name: "one", target: "/fibonacci?n=1", expected: "[0]\n"},
		{name: "two", target: "/fibonacci?n=2", expected: "[0,1]\n"},
		{name: "five", target: "/fibonacci?n=5", expected: "[0,1,1,2,3]\n"},
		{name: "explicit plus sign", target: "/fibonacci?n=%2B5", expected: "[0,1,1,2,3]\n"},
		{name: "other parameters are ignored", target: "/fibonacci?n=2&m=7", expected: "[0,1]\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			rec := request(t, http.MethodGet, test.target)

			require.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
			assert.Equal(t, test.expected, rec.Body.String())
		})
	}
}

// TestFibonacciLargeValues checks that values which do not fit into uint64 or float64
// are sent as exact JSON numbers.
func TestFibonacciLargeValues(t *testing.T) {
	t.Parallel()

	rec := request(t, http.MethodGet, "/fibonacci?n=100")
	require.Equal(t, http.StatusOK, rec.Code)

	var values []json.Number

	decoder := json.NewDecoder(rec.Body)
	decoder.UseNumber()
	require.NoError(t, decoder.Decode(&values))

	require.Len(t, values, maxN)
	assert.Equal(t, "12200160415121876738", values[93].String())
	assert.Equal(t, "19740274219868223167", values[94].String())
	assert.Equal(t, "218922995834555169026", values[99].String())
}

func TestFibonacciInvalidRequest(t *testing.T) {
	t.Parallel()

	const (
		notOnce    = "query parameter n must be specified exactly once"
		notInteger = "n must be an integer between 0 and 100"
	)

	for _, test := range []struct {
		name     string
		target   string
		expected string
	}{
		{name: "missing", target: "/fibonacci", expected: notOnce},
		{name: "repeated", target: "/fibonacci?n=1&n=2", expected: notOnce},
		{name: "empty", target: "/fibonacci?n=", expected: notInteger},
		{name: "not a number", target: "/fibonacci?n=abc", expected: notInteger},
		{name: "fraction", target: "/fibonacci?n=1.5", expected: notInteger},
		{name: "exponent", target: "/fibonacci?n=1e2", expected: notInteger},
		{name: "hexadecimal", target: "/fibonacci?n=0x10", expected: notInteger},
		{name: "leading space", target: "/fibonacci?n=%205", expected: notInteger},
		{name: "plus decoded as space", target: "/fibonacci?n=+5", expected: notInteger},
		{name: "trailing space", target: "/fibonacci?n=5%20", expected: notInteger},
		{name: "beyond int", target: "/fibonacci?n=99999999999999999999", expected: notInteger},
		{name: "negative beyond int", target: "/fibonacci?n=-99999999999999999999", expected: notInteger},
		{name: "negative", target: "/fibonacci?n=-1", expected: "n must not be negative"},
		{name: "above the limit", target: "/fibonacci?n=101", expected: "n must not be greater than 100"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			rec := request(t, http.MethodGet, test.target)

			require.Equal(t, http.StatusBadRequest, rec.Code)
			assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
			assert.JSONEq(t, `{"error": "`+test.expected+`"}`, rec.Body.String())
		})
	}
}

func TestHealth(t *testing.T) {
	t.Parallel()

	rec := request(t, http.MethodGet, "/healthz")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(t, `{"status": "ok"}`, rec.Body.String())
}

func TestRouting(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name     string
		method   string
		target   string
		expected int
	}{
		{name: "head", method: http.MethodHead, target: "/fibonacci?n=5", expected: http.StatusOK},
		{name: "post", method: http.MethodPost, target: "/fibonacci?n=5", expected: http.StatusMethodNotAllowed},
		{name: "delete", method: http.MethodDelete, target: "/fibonacci?n=5", expected: http.StatusMethodNotAllowed},
		{name: "root", method: http.MethodGet, target: "/", expected: http.StatusNotFound},
		{name: "unknown path", method: http.MethodGet, target: "/fibonacci/5", expected: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			rec := request(t, test.method, test.target)

			assert.Equal(t, test.expected, rec.Code)
		})
	}
}
