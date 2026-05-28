package router

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/mrymam/limina/config"
)

// MatchResult はルートマッチの結果を保持する。
type MatchResult struct {
	Route  *Route
	Params map[string]string
}

// Router はルートの登録とマッチングを行う。
type Router struct {
	chi    chi.Router
	routes map[string]*Route // pattern → Route
}

func New() *Router {
	return &Router{
		chi:    chi.NewRouter(),
		routes: make(map[string]*Route),
	}
}

// Register は設定ファイルのルートを登録する。
func (r *Router) Register(cfg *config.Config) error {
	for _, rc := range cfg.Routes {
		route, err := buildRoute(rc)
		if err != nil {
			return err
		}
		r.routes[rc.Path] = route

		methods := rc.Methods
		if len(methods) == 0 {
			methods = []string{
				http.MethodGet, http.MethodPost, http.MethodPut,
				http.MethodPatch, http.MethodDelete,
			}
		}

		for _, method := range methods {
			r.chi.Method(method, rc.Path, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {}))
		}
	}
	return nil
}

// Match はリクエストのメソッドとパスにマッチするルートを返す。
// マッチしない場合は nil を返す。
func (r *Router) Match(method, path string) *MatchResult {
	rctx := chi.NewRouteContext()
	if !r.chi.Match(rctx, method, path) {
		return nil
	}

	route, ok := r.routes[rctx.RoutePattern()]
	if !ok {
		return nil
	}

	params := make(map[string]string, len(rctx.URLParams.Keys))
	for i, key := range rctx.URLParams.Keys {
		if i < len(rctx.URLParams.Values) {
			params[key] = rctx.URLParams.Values[i]
		}
	}

	return &MatchResult{Route: route, Params: params}
}

// Handler は chi の http.Handler を返す。Gateway の HTTP サーバーに渡して使う。
func (r *Router) Handler() http.Handler {
	return r.chi
}

func buildRoute(rc config.RouteConfig) (*Route, error) {
	// config.Load() を経由しない場合も動作するよう、ここでも正規化する
	if rc.Upstream != nil && rc.Aggregate == nil {
		rc.Aggregate = &config.AggregateConfig{
			Upstreams: []config.AggregateUpstream{
				{Key: "", Upstream: rc.Upstream},
			},
		}
	}
	if rc.Aggregate == nil {
		return nil, fmt.Errorf("route %q: upstream or aggregate is required", rc.Path)
	}
	// key 空・1 upstream は proxy、それ以外は aggregate
	routeType := RouteTypeAggregate
	if len(rc.Aggregate.Upstreams) == 1 && rc.Aggregate.Upstreams[0].Key == "" {
		routeType = RouteTypeProxy
	}
	return &Route{
		Pattern:   rc.Path,
		Methods:   rc.Methods,
		Type:      routeType,
		Aggregate: rc.Aggregate,
	}, nil
}
