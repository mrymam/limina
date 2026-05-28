package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "limina-*.yaml")
	require.NoError(t, err)
	_, err = f.WriteString(content)
	require.NoError(t, err)
	return f.Name()
}

func TestLoad(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		path := writeTemp(t, `
port: 9090
routes:
  - path: /api/users
    upstream:
      host: http://user-service:3000
      path: /users
      timeout: 30s
      connect_timeout: 5s
      headers:
        pass:
          - Authorization
        set:
          X-Forwarded-By: limina
        remove:
          - X-Internal-Token
`)
		cfg, err := Load(path)
		require.NoError(t, err)
		assert.Equal(t, 9090, cfg.Port)
		assert.Len(t, cfg.Routes, 1)

		route := cfg.Routes[0]
		require.NotNil(t, route.Aggregate)
		require.Len(t, route.Aggregate.Upstreams, 1)
		u := route.Aggregate.Upstreams[0].Upstream
		assert.Equal(t, "/api/users", route.Path)
		assert.Equal(t, "http://user-service:3000", u.Host)
		assert.Equal(t, "/users", u.Path)
		assert.Equal(t, 30*time.Second, u.Timeout)
		assert.Equal(t, 5*time.Second, u.ConnectTimeout)
		assert.Equal(t, []string{"Authorization"}, u.Headers.Pass)
		assert.Equal(t, map[string]string{"X-Forwarded-By": "limina"}, u.Headers.Set)
		assert.Equal(t, []string{"X-Internal-Token"}, u.Headers.Remove)
		assert.Nil(t, route.Upstream)
	})

	t.Run("port 未設定は起動エラー", func(t *testing.T) {
		path := writeTemp(t, `
routes:
  - path: /api
    upstream:
      host: http://backend:3000
`)
		_, err := Load(path)
		assert.ErrorContains(t, err, "port is required")
	})

	t.Run("aggregate ルート", func(t *testing.T) {
		path := writeTemp(t, `
port: 8080
routes:
  - path: /api/dashboard
    aggregate:
      partial_success: true
      timeout: 5s
      upstreams:
        - key: user
          upstream:
            host: http://user-service:3000
            path: /me
        - key: orders
          upstream:
            host: http://order-service:3001
            path: /recent
`)
		cfg, err := Load(path)
		require.NoError(t, err)

		agg := cfg.Routes[0].Aggregate
		require.NotNil(t, agg)
		assert.True(t, agg.PartialSuccess)
		assert.Equal(t, 5*time.Second, agg.Timeout)
		assert.Len(t, agg.Upstreams, 2)
		assert.Equal(t, "user", agg.Upstreams[0].Key)
		assert.Equal(t, "orders", agg.Upstreams[1].Key)
	})

	t.Run("ファイルが存在しない", func(t *testing.T) {
		_, err := Load(filepath.Join(t.TempDir(), "notfound.yaml"))
		assert.ErrorContains(t, err, "failed to read config file")
	})

	t.Run("不正な YAML", func(t *testing.T) {
		path := writeTemp(t, `invalid: [yaml`)
		_, err := Load(path)
		assert.ErrorContains(t, err, "failed to parse config file")
	})

	t.Run("path が空", func(t *testing.T) {
		path := writeTemp(t, `
port: 8080
routes:
  - upstream:
      host: http://backend:3000
`)
		_, err := Load(path)
		assert.ErrorContains(t, err, "path is required")
	})

	t.Run("upstream も aggregate もない", func(t *testing.T) {
		path := writeTemp(t, `
port: 8080
routes:
  - path: /api
`)
		_, err := Load(path)
		assert.ErrorContains(t, err, "upstream or aggregate is required")
	})
}

func TestUpstreamConfig_EffectiveHosts(t *testing.T) {
	tests := []struct {
		name string
		u    UpstreamConfig
		want []string
	}{
		{
			name: "host のみ",
			u:    UpstreamConfig{Host: "http://backend:3000"},
			want: []string{"http://backend:3000"},
		},
		{
			name: "hosts が優先",
			u: UpstreamConfig{
				Host:  "http://backend-1:3000",
				Hosts: []string{"http://backend-1:3000", "http://backend-2:3000"},
			},
			want: []string{"http://backend-1:3000", "http://backend-2:3000"},
		},
		{
			name: "どちらも未設定",
			u:    UpstreamConfig{},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.u.EffectiveHosts())
		})
	}
}
