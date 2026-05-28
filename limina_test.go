package limina

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestGateway(t *testing.T, yaml string) *Gateway {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "limina-*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(yaml)
	require.NoError(t, err)

	gw, err := New(f.Name())
	require.NoError(t, err)
	return gw
}

func TestGateway_Proxy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer backend.Close()

	gw := newTestGateway(t, `
port: 8080
routes:
  - path: /api/users
    upstream:
      host: `+backend.URL+`
`)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	gw.buildHandler().ServeHTTP(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	body, _ := io.ReadAll(w.Body)
	assert.Equal(t, `{"ok":true}`, string(body))
}

func TestGateway_NotFound(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer backend.Close()

	gw := newTestGateway(t, `
port: 8080
routes:
  - path: /api/users
    upstream:
      host: `+backend.URL+`
`)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	gw.buildHandler().ServeHTTP(w, r)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGateway_HandlerMiddleware(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	gw := newTestGateway(t, `
port: 8080
routes:
  - path: /api
    upstream:
      host: `+backend.URL+`
`)

	called := false
	gw.Use(func(next Handler) Handler {
		return func(ctx *Context) error {
			called = true
			return next(ctx)
		}
	})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api", nil)
	gw.buildHandler().ServeHTTP(w, r)

	assert.True(t, called)
}

func TestGateway_Abort(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	gw := newTestGateway(t, `
port: 8080
routes:
  - path: /api
    upstream:
      host: `+backend.URL+`
`)

	gw.Use(func(next Handler) Handler {
		return func(ctx *Context) error {
			return Abort(http.StatusUnauthorized, "unauthorized")
		}
	})

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api", nil)
	gw.buildHandler().ServeHTTP(w, r)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
