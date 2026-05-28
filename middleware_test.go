package limina

import (
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChain(t *testing.T) {
	order := []string{}

	mw := func(label string) Middleware {
		return func(next Handler) Handler {
			return func(ctx *Context) error {
				order = append(order, label+":before")
				err := next(ctx)
				order = append(order, label+":after")
				return err
			}
		}
	}

	final := func(ctx *Context) error {
		order = append(order, "handler")
		return nil
	}

	h := chain([]Middleware{mw("A"), mw("B"), mw("C")}, final)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	err := h(&Context{Request: r, Response: w})

	require.NoError(t, err)
	assert.Equal(t, []string{
		"A:before", "B:before", "C:before",
		"handler",
		"C:after", "B:after", "A:after",
	}, order)
}

func TestChain_Abort(t *testing.T) {
	reached := false

	mw := func(next Handler) Handler {
		return func(ctx *Context) error {
			return Abort(401, "unauthorized")
		}
	}

	final := func(ctx *Context) error {
		reached = true
		return nil
	}

	h := chain([]Middleware{mw}, final)

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	err := h(&Context{Request: r, Response: w})

	assert.False(t, reached)
	var abortErr *AbortError
	assert.ErrorAs(t, err, &abortErr)
	assert.Equal(t, 401, abortErr.StatusCode)
}
