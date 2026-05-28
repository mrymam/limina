package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/mrymam/limina"
)

// Config は Prometheus メトリクスミドルウェアの設定。
type Config struct {
	// Registerer はメトリクスの登録先。nil の場合は prometheus.DefaultRegisterer を使用する。
	Registerer prometheus.Registerer
	// Gatherer はメトリクスの収集元。nil の場合は prometheus.DefaultGatherer を使用する。
	Gatherer prometheus.Gatherer
}

type Metrics struct {
	middleware limina.Middleware
	handler    http.Handler
}

// New は Prometheus メトリクスを収集する Handler Middleware と /metrics エンドポイントを返す。
func New(cfg Config) *Metrics {
	reg := cfg.Registerer
	if reg == nil {
		reg = prometheus.DefaultRegisterer
	}
	gat := cfg.Gatherer
	if gat == nil {
		gat = prometheus.DefaultGatherer
	}

	requestsTotal := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "limina_requests_total",
		Help: "Total number of HTTP requests processed.",
	}, []string{"method", "path", "status"})

	requestDuration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "limina_request_duration_seconds",
		Help:    "HTTP request latency in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})

	reg.MustRegister(requestsTotal, requestDuration)

	middleware := func(next limina.Handler) limina.Handler {
		return func(ctx *limina.Context) error {
			start := time.Now()

			err := next(ctx)

			status := http.StatusOK
			if rw, ok := ctx.Response.(interface{ Status() int }); ok {
				status = rw.Status()
			}

			labels := prometheus.Labels{
				"method": ctx.Request.Method,
				"path":   ctx.Request.URL.Path,
				"status": strconv.Itoa(status),
			}
			requestsTotal.With(labels).Inc()
			requestDuration.WithLabelValues(ctx.Request.Method, ctx.Request.URL.Path).
				Observe(time.Since(start).Seconds())

			return err
		}
	}

	return &Metrics{
		middleware: middleware,
		handler:    promhttp.HandlerFor(gat, promhttp.HandlerOpts{}),
	}
}

// Middleware は Handler Middleware を返す。
func (m *Metrics) Middleware() limina.Middleware { return m.middleware }

// Handler は /metrics エンドポイント用の http.Handler を返す。
func (m *Metrics) Handler() http.Handler { return m.handler }
