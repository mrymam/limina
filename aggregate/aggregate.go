package aggregate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/mrymam/limina/config"
	"github.com/mrymam/limina/proxy"
)

const defaultTimeout = 10 * time.Second

type result struct {
	key  string
	body []byte
	err  error
}

// Collect は複数の upstream へ並行リクエストを送り、レスポンスを JSON に集約して返す。
// Collect は複数の upstream へ並行リクエストを送り、レスポンスを JSON に集約して返す。
// params はパスパラメーター ({id} など) の展開に使用する。
// clientProvider が nil の場合はデフォルトクライアントを使用する。
func Collect(ctx context.Context, req *http.Request, cfg *config.AggregateConfig, params map[string]string, clientProvider func(*config.UpstreamConfig) *http.Client) ([]byte, int, error) {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	results := make([]result, len(cfg.Upstreams))
	var wg sync.WaitGroup

	for i, u := range cfg.Upstreams {
		wg.Add(1)
		go func(idx int, au config.AggregateUpstream) {
			defer wg.Done()
			results[idx] = fetchOne(ctx, req, au, params, clientProvider)
		}(i, u)
	}

	wg.Wait()

	return buildResponse(results, cfg.PartialSuccess)
}

func fetchOne(ctx context.Context, req *http.Request, au config.AggregateUpstream, params map[string]string, clientProvider func(*config.UpstreamConfig) *http.Client) result {
	outReq := req.Clone(ctx)
	var client *http.Client
	if clientProvider != nil {
		client = clientProvider(au.Upstream)
	}
	resp, err := proxy.Do(outReq, au.Upstream, params, client)
	if err != nil {
		return result{key: au.Key, err: fmt.Errorf("upstream %q failed: %w", au.Key, err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return result{
			key: au.Key,
			err: fmt.Errorf("upstream %q returned %d", au.Key, resp.StatusCode),
		}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result{key: au.Key, err: fmt.Errorf("failed to read upstream %q response: %w", au.Key, err)}
	}

	return result{key: au.Key, body: body}
}

func buildResponse(results []result, partialSuccess bool) ([]byte, int, error) {
	merged := make(map[string]json.RawMessage, len(results))

	for _, r := range results {
		if r.err != nil {
			if !partialSuccess {
				return nil, http.StatusBadGateway, r.err
			}
			merged[r.key] = json.RawMessage("null")
			continue
		}
		merged[r.key] = json.RawMessage(r.body)
	}

	out, err := json.Marshal(merged)
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("failed to marshal aggregate response: %w", err)
	}

	return out, http.StatusOK, nil
}
