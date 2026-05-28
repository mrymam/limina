package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Port   int           `yaml:"port"`
	Routes []RouteConfig `yaml:"routes"`
}

type RouteConfig struct {
	Path      string           `yaml:"path"`
	Methods   []string         `yaml:"methods"`
	Upstream  *UpstreamConfig  `yaml:"upstream"`
	Aggregate *AggregateConfig `yaml:"aggregate"`
	RateLimit *RateLimitConfig `yaml:"rate_limit"`
}

type UpstreamConfig struct {
	Host           string            `yaml:"host"`
	Hosts          []string          `yaml:"hosts"`
	Path           string            `yaml:"path"`
	Timeout        time.Duration     `yaml:"timeout"`
	ConnectTimeout time.Duration     `yaml:"connect_timeout"`
	Headers        *HeadersConfig    `yaml:"headers"`
	LoadBalance    string            `yaml:"load_balance"`
}

// EffectiveHosts は実際に使用するホスト一覧を返す。
// hosts が指定されていればそちらを優先し、なければ host を使う。
func (u *UpstreamConfig) EffectiveHosts() []string {
	if len(u.Hosts) > 0 {
		return u.Hosts
	}
	if u.Host != "" {
		return []string{u.Host}
	}
	return nil
}

type AggregateConfig struct {
	PartialSuccess bool                 `yaml:"partial_success"`
	Timeout        time.Duration        `yaml:"timeout"`
	Upstreams      []AggregateUpstream  `yaml:"upstreams"`
}

type AggregateUpstream struct {
	Key      string          `yaml:"key"`
	Upstream *UpstreamConfig `yaml:"upstream"`
}

type HeadersConfig struct {
	Pass   []string          `yaml:"pass"`
	Set    map[string]string `yaml:"set"`
	Remove []string          `yaml:"remove"`
}

type RateLimitConfig struct {
	Requests int           `yaml:"requests"`
	Window   time.Duration `yaml:"window"`
	Burst    int           `yaml:"burst"`
	Key      string        `yaml:"key"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Port == 0 {
		return fmt.Errorf("port is required")
	}
	for i := range c.Routes {
		route := &c.Routes[i]
		if route.Path == "" {
			return fmt.Errorf("routes[%d]: path is required", i)
		}
		if route.Upstream == nil && route.Aggregate == nil {
			return fmt.Errorf("routes[%d]: upstream or aggregate is required", i)
		}
		// upstream: は Aggregate（1 upstream・key 空）に正規化する
		if route.Upstream != nil && route.Aggregate == nil {
			route.Aggregate = &AggregateConfig{
				Upstreams: []AggregateUpstream{
					{Key: "", Upstream: route.Upstream},
				},
			}
			route.Upstream = nil
		}
	}
	return nil
}
