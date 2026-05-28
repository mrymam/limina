package auth

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

func setInContext(ctx context.Context, key any, value any) context.Context {
	return context.WithValue(ctx, key, value)
}

// ClaimsFromContext はリクエストコンテキストからデフォルトキーで保存されたクレームを取得する。
func ClaimsFromContext(ctx context.Context) (jwt.Claims, bool) {
	v, ok := ctx.Value(contextKeyType("claims")).(jwt.Claims)
	return v, ok
}
