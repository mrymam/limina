package limina

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAbort(t *testing.T) {
	err := Abort(401, "unauthorized")

	var abortErr *AbortError
	assert.True(t, errors.As(err, &abortErr))
	assert.Equal(t, 401, abortErr.StatusCode)
	assert.Equal(t, "unauthorized", abortErr.Message)
	assert.Equal(t, "401: unauthorized", err.Error())
}
