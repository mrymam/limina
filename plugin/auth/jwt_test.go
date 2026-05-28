package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mrymam/limina"
)

var testSecret = []byte("test-secret")

func makeToken(t *testing.T, secret []byte, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := tok.SignedString(secret)
	require.NoError(t, err)
	return s
}

func callMiddleware(t *testing.T, mw limina.Middleware, r *http.Request) (int, error) {
	t.Helper()
	var called bool
	final := limina.Handler(func(ctx *limina.Context) error {
		called = true
		return nil
	})
	h := mw(final)
	w := httptest.NewRecorder()
	ctx := &limina.Context{Request: r, Response: w}
	err := h(ctx)
	_ = called
	return w.Code, err
}

func TestNewJWT_Valid(t *testing.T) {
	token := makeToken(t, testSecret, jwt.MapClaims{
		"sub": "user1",
		"exp": time.Now().Add(time.Hour).Unix(),
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)

	mw := NewJWT(JWTConfig{Secret: testSecret})
	_, err := callMiddleware(t, mw, r)
	assert.NoError(t, err)
}

func TestNewJWT_MissingHeader(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	mw := NewJWT(JWTConfig{Secret: testSecret})
	_, err := callMiddleware(t, mw, r)
	require.Error(t, err)

	var abort *limina.AbortError
	require.ErrorAs(t, err, &abort)
	assert.Equal(t, http.StatusUnauthorized, abort.StatusCode)
}

func TestNewJWT_InvalidToken(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer invalid.token.here")

	mw := NewJWT(JWTConfig{Secret: testSecret})
	_, err := callMiddleware(t, mw, r)
	require.Error(t, err)

	var abort *limina.AbortError
	require.ErrorAs(t, err, &abort)
	assert.Equal(t, http.StatusUnauthorized, abort.StatusCode)
}

func TestNewJWT_WrongSecret(t *testing.T) {
	token := makeToken(t, []byte("other-secret"), jwt.MapClaims{
		"sub": "user1",
		"exp": time.Now().Add(time.Hour).Unix(),
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)

	mw := NewJWT(JWTConfig{Secret: testSecret})
	_, err := callMiddleware(t, mw, r)
	require.Error(t, err)

	var abort *limina.AbortError
	require.ErrorAs(t, err, &abort)
	assert.Equal(t, http.StatusUnauthorized, abort.StatusCode)
}

func TestNewJWT_ClaimsStoredInContext(t *testing.T) {
	token := makeToken(t, testSecret, jwt.MapClaims{
		"sub": "user1",
		"exp": time.Now().Add(time.Hour).Unix(),
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)

	mw := NewJWT(JWTConfig{Secret: testSecret})

	var gotClaims jwt.Claims
	final := limina.Handler(func(ctx *limina.Context) error {
		claims, ok := ClaimsFromContext(ctx.Request.Context())
		assert.True(t, ok)
		gotClaims = claims
		return nil
	})
	h := mw(final)
	w := httptest.NewRecorder()
	ctx := &limina.Context{Request: r, Response: w}
	require.NoError(t, h(ctx))
	assert.NotNil(t, gotClaims)
}
