package limina

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/mrymam/limina/aggregate"
	"github.com/mrymam/limina/config"
	"github.com/mrymam/limina/proxy"
	"github.com/mrymam/limina/router"
)

// Gateway は API Gateway のエントリーポイント。
type Gateway struct {
	cfg                 *config.Config
	router              *router.Router
	handlerMiddlewares  []Middleware
	upstreamMiddlewares []UpstreamMiddleware
	clientFactory       HTTPClientFactory
}

// New は設定ファイルをロードして Gateway を初期化する。
func New(configPath string, opts ...Option) (*Gateway, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	r := router.New()
	if err := r.Register(cfg); err != nil {
		return nil, fmt.Errorf("failed to register routes: %w", err)
	}

	g := &Gateway{cfg: cfg, router: r}
	for _, opt := range opts {
		opt(g)
	}
	return g, nil
}

// Use は Handler Middleware を登録する。登録順に実行される。
func (g *Gateway) Use(m Middleware) {
	g.handlerMiddlewares = append(g.handlerMiddlewares, m)
}

// UseUpstream は Upstream Middleware を登録する。登録順に実行される。
func (g *Gateway) UseUpstream(m UpstreamMiddleware) {
	g.upstreamMiddlewares = append(g.upstreamMiddlewares, m)
}

// Run は HTTP サーバーを起動する。
func (g *Gateway) Run() error {
	addr := fmt.Sprintf(":%d", g.cfg.Port)
	return http.ListenAndServe(addr, g.buildHandler())
}

func (g *Gateway) buildHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := g.router.Match(r.Method, r.URL.Path)
		if result == nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}

		ctx := &Context{
			Request:  r,
			Response: w,
			Params:   result.Params,
		}

		final := g.buildFinalHandler(result.Route)
		h := chain(g.handlerMiddlewares, final)

		if err := h(ctx); err != nil {
			var abortErr *AbortError
			if errors.As(err, &abortErr) {
				http.Error(w, abortErr.Message, abortErr.StatusCode)
				return
			}
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	})
}

func (g *Gateway) buildFinalHandler(route *router.Route) Handler {
	switch route.Type {
	case router.RouteTypeProxy:
		return g.proxyHandler(route)
	case router.RouteTypeAggregate:
		return g.aggregateHandler(route)
	default:
		return func(ctx *Context) error {
			return Abort(http.StatusInternalServerError, "unknown route type")
		}
	}
}

func (g *Gateway) proxyHandler(route *router.Route) Handler {
	upstream := route.Aggregate.Upstreams[0].Upstream

	return func(ctx *Context) error {
		upstreamReq := ctx.Request.Clone(ctx.Request.Context())

		upstreamCtx := &UpstreamContext{
			Parent:   ctx,
			Request:  upstreamReq,
			Upstream: Upstream{Host: upstream.Host, Path: upstream.Path},
		}

		final := UpstreamHandler(func(uctx *UpstreamContext) error {
			var client *http.Client
			if g.clientFactory != nil {
				client = g.clientFactory(uctx.Upstream)
			}
			resp, err := proxy.Do(uctx.Request, upstream, ctx.Params, client)
			if err != nil {
				return Abort(http.StatusBadGateway, "bad gateway")
			}
			uctx.Response = resp
			return nil
		})

		h := chainUpstream(g.upstreamMiddlewares, final)
		if err := h(upstreamCtx); err != nil {
			return err
		}

		return copyResponse(ctx.Response, upstreamCtx.Response)
	}
}

func (g *Gateway) aggregateHandler(route *router.Route) Handler {
	return func(ctx *Context) error {
		var clientFn func(*config.UpstreamConfig) *http.Client
		if g.clientFactory != nil {
			f := g.clientFactory
			clientFn = func(u *config.UpstreamConfig) *http.Client {
				return f(Upstream{Host: u.Host, Path: u.Path})
			}
		}
		body, status, err := aggregate.Collect(
			ctx.Request.Context(),
			ctx.Request,
			route.Aggregate,
			ctx.Params,
			clientFn,
		)
		if err != nil {
			return Abort(status, "bad gateway")
		}

		ctx.Response.Header().Set("Content-Type", "application/json")
		ctx.Response.WriteHeader(status)
		_, err = ctx.Response.Write(body)
		return err
	}
}

func copyResponse(w http.ResponseWriter, resp *http.Response) error {
	if resp == nil {
		return fmt.Errorf("upstream returned no response")
	}
	defer resp.Body.Close()

	for k, vs := range resp.Header {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)

	buf := make([]byte, 32*1024)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return werr
			}
		}
		if err != nil {
			break
		}
	}
	return nil
}

