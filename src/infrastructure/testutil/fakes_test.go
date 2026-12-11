package testutil

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFakeCursor(t *testing.T) {
	t.Run("iterates and decodes values", func(t *testing.T) {
		cursor := &FakeCursor{Values: []interface{}{"first", "second"}, Index: -1}
		var values []string
		for cursor.Next(context.Background()) {
			var value string
			if !assert.NoError(t, cursor.Decode(&value)) {
				return
			}
			values = append(values, value)
		}
		assert.Equal(t, []string{"first", "second"}, values)
		assert.NoError(t, cursor.Close(context.Background()))
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("rejects decoding without a current value", func(t *testing.T) {
		cursor := &FakeCursor{Values: []interface{}{"first"}, Index: -1}
		var value string
		assert.ErrorContains(t, cursor.Decode(&value), "without a current cursor value")
	})

	t.Run("rejects an invalid target", func(t *testing.T) {
		cursor := &FakeCursor{Values: []interface{}{"first"}, Index: 0}
		assert.ErrorContains(t, cursor.Decode(""), "non-nil pointer")
		var target *string
		assert.ErrorContains(t, cursor.Decode(target), "non-nil pointer")
		var number int
		assert.ErrorContains(t, cursor.Decode(&number), "cannot decode into")
	})

	t.Run("returns configured errors", func(t *testing.T) {
		decodeErr := errors.New("decode failed")
		cursorErr := errors.New("cursor failed")
		cursor := &FakeCursor{Values: []interface{}{"first"}, DecodeErr: decodeErr, CursorErr: cursorErr, Index: 0}
		var value string
		assert.ErrorIs(t, cursor.Decode(&value), decodeErr)
		assert.ErrorIs(t, cursor.Err(), cursorErr)
	})
}
