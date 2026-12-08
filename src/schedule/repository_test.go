package schedule

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/stretchr/testify/assert"
)

func TestIterateSlots(t *testing.T) {
	t.Run("returns a decode failure and closes the cursor", func(t *testing.T) {
		cursor := slotCursor(Slot{Id: "slot-1"})
		cursor.DecodeErr = errors.New("decode failed")
		actual, err := iterateSlots(cursor)
		assert.Nil(t, actual)
		assert.ErrorIs(t, err, constants.ErrDataParse)
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("returns a cursor failure and closes the cursor", func(t *testing.T) {
		cursor := slotCursor()
		cursor.CursorErr = errors.New("cursor failed")
		actual, err := iterateSlots(cursor)
		assert.Nil(t, actual)
		assert.EqualError(t, err, "cursor failed")
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("decodes all slots and closes the cursor", func(t *testing.T) {
		cursor := slotCursor(Slot{Id: "slot-1", Type: "movie"}, Slot{Id: "slot-2", Type: "interview"})
		actual, err := iterateSlots(cursor)
		assert.NoError(t, err)
		assert.Equal(t, []Slot{{Id: "slot-1", Type: "movie"}, {Id: "slot-2", Type: "interview"}}, actual)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}

func TestGenerateOmissionOptions(t *testing.T) {
	t.Run("omits expanded movie fields from standard slots", func(t *testing.T) {
		options := generateOmissionOptions(false)
		assert.Equal(t, infra.Query{"directors": 0, "original_title": 0, "genres": 0, "languages": 0, "countries": 0}, options.Projection)
	})

	t.Run("omits display fields for screen IDs", func(t *testing.T) {
		options := generateOmissionOptions(true)
		assert.Equal(t, infra.Query{"duration": 0, "start": 0, "title": 0, "synopsis": 0, "directors": 0, "original_title": 0, "year": 0, "genres": 0, "languages": 0, "countries": 0}, options.Projection)
	})
}

func TestExtractScreenIds(t *testing.T) {
	t.Run("returns a decode failure and closes the cursor", func(t *testing.T) {
		cursor := slotCursor(Slot{ScreenId: "screen-1"})
		cursor.DecodeErr = errors.New("decode failed")
		actual, err := extractScreenIds(cursor)
		assert.Nil(t, actual)
		assert.ErrorIs(t, err, constants.ErrDataParse)
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("returns a cursor failure and closes the cursor", func(t *testing.T) {
		cursor := &testutil.FakeCursor{CursorErr: errors.New("cursor failed"), Index: -1}
		actual, err := extractScreenIds(cursor)
		assert.Nil(t, actual)
		assert.EqualError(t, err, "cursor failed")
		assert.Equal(t, 1, cursor.CloseCalls)
	})

	t.Run("keeps populated screen IDs and skips empty ones", func(t *testing.T) {
		cursor := slotCursor(Slot{ScreenId: "screen-1"}, Slot{}, Slot{ScreenId: "screen-2"})
		actual, err := extractScreenIds(cursor)
		assert.NoError(t, err)
		assert.Equal(t, []string{"screen-1", "screen-2"}, actual)
		assert.Equal(t, 1, cursor.CloseCalls)
	})
}
