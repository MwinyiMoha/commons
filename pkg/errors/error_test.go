package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestError(t *testing.T) {

	t.Run("Error", func(t *testing.T) {
		err := WrapError(nil, Internal, "error ocurred")
		assert.Equal(t, err.Error(), "code: 4, message: error ocurred")

		orig := errors.New("original error")
		err = WrapError(orig, Internal, "wrapped error")

		assert.NotNil(t, err)

		customErr, ok := err.(*Error)
		assert.True(t, ok)
		assert.Equal(t, customErr.Error(), "code: 4, message: wrapped error, original error: original error")
	})

	t.Run("Code", func(t *testing.T) {
		orig := errors.New("original error")
		err := WrapError(orig, Internal, "wrapped error")

		assert.NotNil(t, err)

		customErr, _ := err.(*Error)
		assert.Equal(t, customErr.Code(), Internal)
	})

	t.Run("Unwrap", func(t *testing.T) {
		orig := errors.New("original error")
		err := WrapError(orig, Internal, "wrapped error")

		assert.True(t, errors.Is(err, orig))
	})

	t.Run("With Violations", func(t *testing.T) {
		v := []*FieldViolation{
			{"name", "required"},
		}
		err := NewValidationError(v, "bad request")
		require.Error(t, err)
		assert.Equal(t, 1, len(err.FieldViolations))
		assert.Equal(t, err.Error(), "validation error(s): [name: required]")
	})
}

func TestNewErrorHelpers(t *testing.T) {
	t.Run("Wrap Existing Error", func(t *testing.T) {
		err := WrapError(errors.New("db"), Internal, "failed: %s", "query")
		_, ok := err.(*Error)
		require.True(t, ok)
	})

	t.Run("New Error", func(t *testing.T) {
		err := NewErrorf(NotFound, "missing %s", "record")
		cerr := err.(*Error)
		assert.Equal(t, "missing record", cerr.Message)
	})
}

func TestNewValidationError(t *testing.T) {
	e := NewValidationError([]*FieldViolation{
		{Field: "Name", Description: "required"},
	}, "bad request")

	assert.Equal(t, InvalidArgument, e.ErrCode)
	assert.Equal(t, "bad request", e.Message)
	assert.Len(t, e.FieldViolations, 1)
}

func TestNewValidationErrorDefaultMessage(t *testing.T) {
	e := NewValidationError(nil)

	assert.Equal(t, InvalidArgument, e.ErrCode)
	assert.Equal(t, "bad request", e.Message)
	assert.Nil(t, e.FieldViolations)
}
