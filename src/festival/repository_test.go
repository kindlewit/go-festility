package festival

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/stretchr/testify/assert"
)

func TestIterateFestivals(t *testing.T) {
	t.Run("decodes and closes the cursor", func(t *testing.T) {
		cursor := &testutil.FakeCursor{Values: []interface{}{Fest{Id: "a"}, Fest{Id: "b"}}, Index: -1}
		docs, err := iterateFestivals(cursor)

		assert.NoError(t, err)
		assert.Equal(t, []Fest{{Id: "a"}, {Id: "b"}}, docs)
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("maps decode errors", func(t *testing.T) {
		cursor := &testutil.FakeCursor{Values: []interface{}{Fest{Id: "a"}}, DecodeErr: errors.New("cannot decode"), Index: -1}
		_, err := iterateFestivals(cursor)

		assert.ErrorIs(t, err, constants.ErrDataParse)
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("returns cursor errors", func(t *testing.T) {
		cursor := &testutil.FakeCursor{CursorErr: errors.New("cursor failed"), Index: -1}
		_, err := iterateFestivals(cursor)

		assert.EqualError(t, err, "cursor failed")
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}
