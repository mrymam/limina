package router

import "github.com/mrymam/limina/config"

type RouteType int

const (
	RouteTypeProxy     RouteType = iota + 1
	RouteTypeAggregate
)

// Route はマッチしたルートの情報を保持する。
// upstream: 指定のルートも内部では Aggregate（1 upstream・key 空）として扱う。
type Route struct {
	Pattern   string
	Methods   []string
	Type      RouteType
	Aggregate *config.AggregateConfig
}
