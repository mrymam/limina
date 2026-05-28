package router

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrymam/limina/config"
)

func newTestRouter(t *testing.T, routes []config.RouteConfig) *Router {
	t.Helper()
	r := New()
	err := r.Register(&config.Config{Routes: routes})
	require.NoError(t, err)
	return r
}

func TestRouter_Match(t *testing.T) {
	r := newTestRouter(t, []config.RouteConfig{
		{
			Path:     "/api/users",
			Methods:  []string{"GET", "POST"},
			Upstream: &config.UpstreamConfig{Host: "http://user-service:3000"},
		},
		{
			Path:     "/api/users/{id}",
			Methods:  []string{"GET"},
			Upstream: &config.UpstreamConfig{Host: "http://user-service:3000"},
		},
	})

	t.Run("パスマッチ", func(t *testing.T) {
		result := r.Match("GET", "/api/users")
		require.NotNil(t, result)
		assert.Equal(t, RouteTypeProxy, result.Route.Type)
	})

	t.Run("パスパラメータの抽出", func(t *testing.T) {
		result := r.Match("GET", "/api/users/123")
		require.NotNil(t, result)
		assert.Equal(t, "123", result.Params["id"])
	})

	t.Run("メソッド不一致", func(t *testing.T) {
		result := r.Match("DELETE", "/api/users")
		assert.Nil(t, result)
	})

	t.Run("パス不一致", func(t *testing.T) {
		result := r.Match("GET", "/unknown")
		assert.Nil(t, result)
	})
}

func TestRouter_Match_Aggregate(t *testing.T) {
	r := newTestRouter(t, []config.RouteConfig{
		{
			Path: "/api/dashboard",
			Aggregate: &config.AggregateConfig{
				Upstreams: []config.AggregateUpstream{
					{Key: "user", Upstream: &config.UpstreamConfig{Host: "http://user-service:3000"}},
				},
			},
		},
	})

	result := r.Match("GET", "/api/dashboard")
	require.NotNil(t, result)
	assert.Equal(t, RouteTypeAggregate, result.Route.Type)
	assert.NotNil(t, result.Route.Aggregate)
}

func TestRouter_Match_MethodsDefault(t *testing.T) {
	r := newTestRouter(t, []config.RouteConfig{
		{
			Path:     "/api/items",
			Upstream: &config.UpstreamConfig{Host: "http://backend:3000"},
		},
	})

	// methods 未指定の場合、主要メソッドすべてにマッチする
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		result := r.Match(method, "/api/items")
		assert.NotNil(t, result, "method %s should match", method)
	}
}
