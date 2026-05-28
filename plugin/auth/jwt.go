package auth

import (
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"

	"github.com/mrymam/limina"
)

// JWTConfig は JWT 認証ミドルウェアの設定。
type JWTConfig struct {
	// Secret は HMAC 署名の秘密鍵。
	Secret []byte
	// ContextKey は検証済みクレームを Context.Request.Context() に保存するキー。省略時は "claims"。
	ContextKey any
}

func (c JWTConfig) contextKey() any {
	if c.ContextKey != nil {
		return c.ContextKey
	}
	return contextKeyType("claims")
}

type contextKeyType string

// NewJWT は Authorization: Bearer <token> ヘッダーを検証する Handler Middleware を返す。
// 検証に成功したクレームはリクエストコンテキストに保存される。
func NewJWT(cfg JWTConfig) limina.Middleware {
	return func(next limina.Handler) limina.Handler {
		return func(ctx *limina.Context) error {
			token, err := extractBearer(ctx.Request)
			if err != nil {
				return limina.Abort(http.StatusUnauthorized, err.Error())
			}

			parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return cfg.Secret, nil
			})
			if err != nil || !parsed.Valid {
				return limina.Abort(http.StatusUnauthorized, "invalid token")
			}

			reqWithClaims := ctx.Request.WithContext(
				setInContext(ctx.Request.Context(), cfg.contextKey(), parsed.Claims),
			)
			ctx.Request = reqWithClaims

			return next(ctx)
		}
	}
}

func extractBearer(r *http.Request) (string, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", &missingTokenError{}
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", &invalidHeaderError{}
	}
	return parts[1], nil
}

type missingTokenError struct{}

func (e *missingTokenError) Error() string { return "authorization header is missing" }

type invalidHeaderError struct{}

func (e *invalidHeaderError) Error() string { return "authorization header format must be Bearer <token>" }
