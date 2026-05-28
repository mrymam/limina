package tracing

import (
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/mrymam/limina"
)

// Config は OpenTelemetry トレーシングミドルウェアの設定。
type Config struct {
	// TracerName はトレーサー名。省略時は "limina"。
	TracerName string
	// TracerProvider は使用する TracerProvider。nil の場合は otel.GetTracerProvider() を使用する。
	TracerProvider trace.TracerProvider
}

// New は OpenTelemetry でリクエストをトレースする Handler Middleware を返す。
func New(cfg Config) limina.Middleware {
	name := cfg.TracerName
	if name == "" {
		name = "limina"
	}

	var tp trace.TracerProvider
	if cfg.TracerProvider != nil {
		tp = cfg.TracerProvider
	} else {
		tp = otel.GetTracerProvider()
	}

	tracer := tp.Tracer(name)

	return func(next limina.Handler) limina.Handler {
		return func(ctx *limina.Context) error {
			spanName := fmt.Sprintf("%s %s", ctx.Request.Method, ctx.Request.URL.Path)
			spanCtx, span := tracer.Start(ctx.Request.Context(), spanName,
				trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(
					attribute.String("http.method", ctx.Request.Method),
					attribute.String("http.url", ctx.Request.URL.String()),
					attribute.String("http.host", ctx.Request.Host),
				),
			)
			defer span.End()

			ctx.Request = ctx.Request.WithContext(spanCtx)

			err := next(ctx)
			if err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			} else {
				span.SetStatus(codes.Ok, "")
			}

			return err
		}
	}
}
