package aggregate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrymam/limina/config"
)

func defaultClient(_ *config.UpstreamConfig) *http.Client { return &http.Client{} }

func newBackend(t *testing.T, body string, status int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func TestCollect(t *testing.T) {
	userBackend := newBackend(t, `{"id":1,"name":"Alice"}`, http.StatusOK)
	orderBackend := newBackend(t, `[{"id":10}]`, http.StatusOK)
	defer userBackend.Close()
	defer orderBackend.Close()

	cfg := &config.AggregateConfig{
		Upstreams: []config.AggregateUpstream{
			{Key: "user", Upstream: &config.UpstreamConfig{Host: userBackend.URL}},
			{Key: "orders", Upstream: &config.UpstreamConfig{Host: orderBackend.URL}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard", nil)
	body, status, err := Collect(context.Background(), req, cfg, nil, defaultClient)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)

	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &got))
	assert.JSONEq(t, `{"id":1,"name":"Alice"}`, string(got["user"]))
	assert.JSONEq(t, `[{"id":10}]`, string(got["orders"]))
}

func TestCollect_PartialSuccess(t *testing.T) {
	userBackend := newBackend(t, `{"id":1}`, http.StatusOK)
	errorBackend := newBackend(t, `error`, http.StatusInternalServerError)
	defer userBackend.Close()
	defer errorBackend.Close()

	cfg := &config.AggregateConfig{
		PartialSuccess: true,
		Upstreams: []config.AggregateUpstream{
			{Key: "user", Upstream: &config.UpstreamConfig{Host: userBackend.URL}},
			{Key: "orders", Upstream: &config.UpstreamConfig{Host: errorBackend.URL}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	body, status, err := Collect(context.Background(), req, cfg, nil, defaultClient)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)

	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &got))
	assert.JSONEq(t, `{"id":1}`, string(got["user"]))
	assert.Equal(t, "null", string(got["orders"]))
}

func TestCollect_ErrorWithoutPartialSuccess(t *testing.T) {
	userBackend := newBackend(t, `{"id":1}`, http.StatusOK)
	errorBackend := newBackend(t, `error`, http.StatusInternalServerError)
	defer userBackend.Close()
	defer errorBackend.Close()

	cfg := &config.AggregateConfig{
		PartialSuccess: false,
		Upstreams: []config.AggregateUpstream{
			{Key: "user", Upstream: &config.UpstreamConfig{Host: userBackend.URL}},
			{Key: "orders", Upstream: &config.UpstreamConfig{Host: errorBackend.URL}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	_, status, err := Collect(context.Background(), req, cfg, nil, defaultClient)

	assert.Error(t, err)
	assert.Equal(t, http.StatusBadGateway, status)
}

func TestCollect_Timeout(t *testing.T) {
	slowBackend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer slowBackend.Close()

	cfg := &config.AggregateConfig{
		Timeout:        50 * time.Millisecond,
		PartialSuccess: true,
		Upstreams: []config.AggregateUpstream{
			{Key: "slow", Upstream: &config.UpstreamConfig{Host: slowBackend.URL}},
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	body, status, err := Collect(context.Background(), req, cfg, nil, defaultClient)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)

	var got map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &got))
	assert.Equal(t, "null", string(got["slow"]))
}
