package logger

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/mrymam/limina"
)

// Config はログミドルウェアの設定。
type Config struct {
	// Logger は使用する slog.Logger。nil の場合は slog.Default() を使用する。
	Logger *slog.Logger
}

// New はリクエスト/レスポンスをslogで記録する Handler Middleware を返す。
func New(cfg Config) limina.Middleware {
	l := cfg.Logger
	if l == nil {
		l = slog.Default()
	}

	return func(next limina.Handler) limina.Handler {
		return func(ctx *limina.Context) error {
			start := time.Now()

			err := next(ctx)

			status := http.StatusOK
			if rw, ok := ctx.Response.(interface{ Status() int }); ok {
				status = rw.Status()
			}

			attrs := []slog.Attr{
				slog.String("method", ctx.Request.Method),
				slog.String("path", ctx.Request.URL.Path),
				slog.Int("status", status),
				slog.Duration("latency", time.Since(start)),
			}
			if err != nil {
				attrs = append(attrs, slog.String("error", err.Error()))
			}

			l.LogAttrs(ctx.Request.Context(), slog.LevelInfo, "request", attrs...)

			return err
		}
	}
}
