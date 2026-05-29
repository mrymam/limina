package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrymam/limina/config"
)

func TestDo(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", "ok")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))
	}))
	defer backend.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	upstream := &config.UpstreamConfig{Host: backend.URL}

	resp, err := Do(req, upstream, nil, &http.Client{})
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "hello", string(body))
}

func TestDo_UpstreamPath(t *testing.T) {
	var gotPath string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	upstream := &config.UpstreamConfig{
		Host: backend.URL,
		Path: "/internal/users",
	}

	resp, err := Do(req, upstream, nil, &http.Client{})
	require.NoError(t, err)
	resp.Body.Close()

	assert.Equal(t, "/internal/users", gotPath)
}

func TestDo_PathParamExpansion(t *testing.T) {
	var gotPath string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/users/42", nil)
	upstream := &config.UpstreamConfig{
		Host: backend.URL,
		Path: "/internal/users/{id}",
	}

	resp, err := Do(req, upstream, map[string]string{"id": "42"}, &http.Client{})
	require.NoError(t, err)
	resp.Body.Close()

	assert.Equal(t, "/internal/users/42", gotPath)
}

func TestDo_Headers(t *testing.T) {
	var gotHeaders http.Header
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token")
	req.Header.Set("X-Internal", "secret")
	req.Header.Set("X-Keep", "yes")

	upstream := &config.UpstreamConfig{
		Host: backend.URL,
		Headers: &config.HeadersConfig{
			Pass:   []string{"Authorization"},
			Set:    map[string]string{"X-Forwarded-By": "limina"},
			Remove: []string{"X-Keep"},
		},
	}

	resp, err := Do(req, upstream, nil, &http.Client{})
	require.NoError(t, err)
	resp.Body.Close()

	assert.Equal(t, "Bearer token", gotHeaders.Get("Authorization"))
	assert.Equal(t, "limina", gotHeaders.Get("X-Forwarded-By"))
	assert.Empty(t, gotHeaders.Get("X-Internal"))
	assert.Empty(t, gotHeaders.Get("X-Keep"))
}

func TestSelectHost_RoundRobin(t *testing.T) {
	rrCounter.Store(0)
	upstream := &config.UpstreamConfig{
		Hosts:       []string{"http://a:3000", "http://b:3000", "http://c:3000"},
		LoadBalance: "round_robin",
	}

	hosts := make([]string, 6)
	for i := range hosts {
		h, err := selectHost(upstream)
		require.NoError(t, err)
		hosts[i] = h
	}

	assert.Equal(t, "http://a:3000", hosts[0])
	assert.Equal(t, "http://b:3000", hosts[1])
	assert.Equal(t, "http://c:3000", hosts[2])
	assert.Equal(t, "http://a:3000", hosts[3])
}

func TestSelectHost_NoHosts(t *testing.T) {
	_, err := selectHost(&config.UpstreamConfig{})
	assert.ErrorContains(t, err, "no upstream hosts configured")
}
