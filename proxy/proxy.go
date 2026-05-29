package proxy

import (
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/mrymam/limina/config"
)

// Do は upstream へリクエストを転送し、レスポンスを返す。
// params はパスパラメーター ({id} など) の展開に使用する。
// client が nil の場合は upstream の設定からデフォルトクライアントを生成する。
func Do(req *http.Request, upstream *config.UpstreamConfig, params map[string]string, client *http.Client) (*http.Response, error) {
	host, err := selectHost(upstream)
	if err != nil {
		return nil, err
	}

	target, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("failed to parse upstream host: %w", err)
	}

	outReq := req.Clone(req.Context())
	outReq.URL.Scheme = target.Scheme
	outReq.URL.Host = target.Host
	if upstream.Path != "" {
		outReq.URL.Path = expandPath(upstream.Path, params)
	}
	outReq.RequestURI = ""
	outReq.Host = target.Host

	applyHeaders(outReq, upstream.Headers)

	if client == nil {
		client = buildClient(upstream)
	}
	resp, err := client.Do(outReq)
	if err != nil {
		return nil, fmt.Errorf("failed to request upstream: %w", err)
	}

	return resp, nil
}

func expandPath(path string, params map[string]string) string {
	for k, v := range params {
		path = strings.ReplaceAll(path, "{"+k+"}", v)
	}
	return path
}

func applyHeaders(req *http.Request, h *config.HeadersConfig) {
	if h == nil {
		return
	}

	// pass が指定されている場合はホワイトリストとして機能させる
	if len(h.Pass) > 0 {
		allowed := make(map[string]struct{}, len(h.Pass))
		for _, k := range h.Pass {
			allowed[http.CanonicalHeaderKey(k)] = struct{}{}
		}
		for k := range req.Header {
			if _, ok := allowed[k]; !ok {
				delete(req.Header, k)
			}
		}
	}

	for _, k := range h.Remove {
		req.Header.Del(k)
	}

	for k, v := range h.Set {
		req.Header.Set(k, v)
	}
}

func buildClient(upstream *config.UpstreamConfig) *http.Client {
	timeout := upstream.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			ResponseHeaderTimeout: timeout,
		},
	}
}

// ラウンドロビン用カウンター
var rrCounter atomic.Uint64

func selectHost(upstream *config.UpstreamConfig) (string, error) {
	hosts := upstream.EffectiveHosts()
	if len(hosts) == 0 {
		return "", fmt.Errorf("no upstream hosts configured")
	}
	if len(hosts) == 1 {
		return hosts[0], nil
	}

	switch upstream.LoadBalance {
	case "random":
		return hosts[rand.IntN(len(hosts))], nil
	case "least_conn":
		// least_conn は実装コストが高いため round_robin にフォールバック
		fallthrough
	default: // round_robin
		idx := rrCounter.Add(1) - 1
		return hosts[idx%uint64(len(hosts))], nil
	}
}

// ReverseProxy は chi などの http.Handler として使える逆プロキシを返す。
func ReverseProxy(upstream *config.UpstreamConfig) (http.Handler, error) {
	host, err := selectHost(upstream)
	if err != nil {
		return nil, err
	}
	target, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("failed to parse upstream host: %w", err)
	}
	rp := httputil.NewSingleHostReverseProxy(target)
	return rp, nil
}
