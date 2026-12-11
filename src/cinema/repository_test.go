package cinema

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/stretchr/testify/assert"
)

func TestVerifyScreensAreAtSameCinema(t *testing.T) {
	tests := []struct {
		name     string
		screens  []Screen
		expected bool
	}{
		{
			name:     "screens for one cinema",
			screens:  []Screen{{CinemaId: "cinema-1"}, {CinemaId: "cinema-1"}},
			expected: true,
		},
		{
			name:     "screens for different cinemas",
			screens:  []Screen{{CinemaId: "cinema-1"}, {CinemaId: "cinema-2"}},
			expected: false,
		},
		{
			name:     "screens without a cinema ID are invalid",
			screens:  []Screen{{CinemaId: ""}, {CinemaId: ""}},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, verifyScreensAreAtSameCinema(tt.screens))
		})
	}
}

func TestIterateCinemas(t *testing.T) {
	t.Run("decodes every cinema and closes the cursor", func(t *testing.T) {
		cursor := &testutil.FakeCursor{
			Values: []interface{}{Cinema{Id: "cinema-1", Name: "Astor"}, Cinema{Id: "cinema-2", Name: "Nova"}},
			Index:  -1,
		}

		docs, err := iterateCinemas(cursor)

		assert.NoError(t, err)
		assert.Equal(t, []Cinema{{Id: "cinema-1", Name: "Astor"}, {Id: "cinema-2", Name: "Nova"}}, docs)
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("maps decoding failures to a domain error", func(t *testing.T) {
		cursor := &testutil.FakeCursor{
			Values:    []interface{}{Cinema{Id: "cinema-1"}},
			DecodeErr: errors.New("cannot decode cinema"),
			Index:     -1,
		}

		_, err := iterateCinemas(cursor)

		assert.ErrorIs(t, err, constants.ErrDataParse)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}

func TestIterateScreens(t *testing.T) {
	cursor := &testutil.FakeCursor{
		Values: []interface{}{Screen{Id: "screen-1", CinemaId: "cinema-1"}},
		Index:  -1,
	}

	docs, err := iterateScreens(cursor)

	assert.NoError(t, err)
	assert.Equal(t, []Screen{{Id: "screen-1", CinemaId: "cinema-1"}}, docs)
	assert.Equal(t, 1, cursor.CloseCalls)
}
