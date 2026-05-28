package metrics

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrymam/limina"
)

func TestNew_RecordsMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := New(Config{Registerer: reg, Gatherer: reg})

	mw := m.Middleware()
	final := limina.Handler(func(ctx *limina.Context) error { return nil })
	h := mw(final)

	r := httptest.NewRequest(http.MethodGet, "/api", nil)
	w := httptest.NewRecorder()
	ctx := &limina.Context{Request: r, Response: w}
	require.NoError(t, h(ctx))

	metricsReq := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsW := httptest.NewRecorder()
	m.Handler().ServeHTTP(metricsW, metricsReq)

	body, _ := io.ReadAll(metricsW.Body)
	assert.True(t, strings.Contains(string(body), "limina_requests_total"))
	assert.True(t, strings.Contains(string(body), "limina_request_duration_seconds"))
}
