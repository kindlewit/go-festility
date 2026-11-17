package festival

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/kindlewit/go-festility/src/utils"
	"github.com/stretchr/testify/assert"
)

func TestBuildPaginationOptions(t *testing.T) {
	tests := []struct {
		name      string
		optionals []int64
		wantLimit int64
		wantSkip  int64
	}{
		{"defaults", nil, constants.SlotPageLimit, 0},
		{"limit only", []int64{12}, 12, 0},
		{"limit and skip", []int64{12, 8}, 12, 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := utils.BuildPaginationOptions(tt.optionals...)
			if !assert.NotNil(t, opts.Limit) || !assert.NotNil(t, opts.Skip) {
				return
			}
			assert.Equal(t, tt.wantLimit, *opts.Limit)
			assert.Equal(t, tt.wantSkip, *opts.Skip)
		})
	}
}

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
