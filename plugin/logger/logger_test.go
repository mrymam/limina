package logger

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrymam/limina"
)

func TestNew_LogsRequest(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, nil))

	mw := New(Config{Logger: l})
	final := limina.Handler(func(ctx *limina.Context) error { return nil })
	h := mw(final)

	r := httptest.NewRequest(http.MethodGet, "/hello", nil)
	w := httptest.NewRecorder()
	ctx := &limina.Context{Request: r, Response: w}

	require.NoError(t, h(ctx))
	assert.Contains(t, buf.String(), `"path":"/hello"`)
	assert.Contains(t, buf.String(), `"method":"GET"`)
}

func TestNew_NilLoggerUsesDefault(t *testing.T) {
	mw := New(Config{})
	final := limina.Handler(func(ctx *limina.Context) error { return nil })
	h := mw(final)

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	ctx := &limina.Context{Request: r, Response: w}
	require.NoError(t, h(ctx))
}
