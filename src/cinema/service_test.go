package cinema

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/stretchr/testify/assert"
)

func TestCreateCinemaScreens(t *testing.T) {
	t.Run("rejects screens that target different cinemas with a validation error", func(t *testing.T) {
		screens := &testutil.FakeRepository[Screen]{}
		service := CinemaScreenService{screens: screens}

		success, err := service.CreateCinemaScreens([]Screen{
			{Id: "screen-1", CinemaId: "cinema-1"},
			{Id: "screen-2", CinemaId: "cinema-2"},
		})

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrIncorrectInput)
		assert.Empty(t, screens.InsertManyCalls)
	})

	t.Run("rejects an empty screen list", func(t *testing.T) {
		screens := &testutil.FakeRepository[Screen]{
			InsertManyResult: &infra.InsertResult{IDs: []interface{}{}},
		}
		service := CinemaScreenService{screens: screens}

		empty := []Screen{}

		success, err := service.CreateCinemaScreens(empty)

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrIncorrectInput)
		assert.Empty(t, screens.InsertManyCalls)
	})

	t.Run("rejects a none screen list", func(t *testing.T) {
		screens := &testutil.FakeRepository[Screen]{
			InsertManyResult: &infra.InsertResult{IDs: []interface{}{}},
		}
		service := CinemaScreenService{screens: screens}

		success, err := service.CreateCinemaScreens(nil)

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrIncorrectInput)
		assert.Empty(t, screens.InsertManyCalls)
	})

	t.Run("normalizes screen fields before bulk insertion", func(t *testing.T) {
		screens := &testutil.FakeRepository[Screen]{
			InsertManyResult: &infra.InsertResult{IDs: []interface{}{"screen-1"}},
		}
		service := CinemaScreenService{screens: screens}

		success, err := service.CreateCinemaScreens([]Screen{{
			Id:       " screen-1 ",
			Name:     " Main theatre ",
			CinemaId: " cinema-1 ",
		}})

		assert.NoError(t, err)
		assert.True(t, success)
		assert.Equal(t, [][]interface{}{{Screen{Id: "screen-1", Name: "Main theatre", CinemaId: "cinema-1"}}}, screens.InsertManyCalls)
	})

	t.Run("maps infrastructure insertion errors", func(t *testing.T) {
		screens := &testutil.FakeRepository[Screen]{InsertManyErr: errors.New("write failed")}
		service := CinemaScreenService{screens: screens}

		success, err := service.CreateCinemaScreens([]Screen{{CinemaId: "cinema-1"}})

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
}

func TestCinemaAndScreenLookupServices(t *testing.T) {
	t.Run("gets a cinema by ID through the cinema repository", func(t *testing.T) {
		cinema := Cinema{Id: "cinema-1", Name: "Astor", City: "Melbourne"}
		cinemas := &testutil.FakeRepository[Cinema]{RetrieveResult: &cinema}
		service := CinemaScreenService{cinemas: cinemas}

		actual, err := service.GetCinema(cinema.Id)

		assert.NoError(t, err)
		assert.Equal(t, cinema, actual)
		assert.Equal(t, []infra.Query{{"id": cinema.Id}}, cinemas.RetrieveQueries)
	})

	t.Run("gets screens by cinema ID through the screen repository", func(t *testing.T) {
		cursor := &testutil.FakeCursor{Values: []interface{}{Screen{Id: "screen-1", CinemaId: "cinema-1"}}, Index: -1}
		screens := &testutil.FakeRepository[Screen]{RetrieveManyResult: cursor}
		service := CinemaScreenService{screens: screens}

		actual, err := service.GetCinemaScreens("cinema-1")

		assert.NoError(t, err)
		assert.Equal(t, []Screen{{Id: "screen-1", CinemaId: "cinema-1"}}, actual)
		assert.Equal(t, []infra.Query{{"cinema_id": "cinema-1"}}, screens.RetrieveManyQueries)
	})
}

func TestReplaceAndDeleteCinema(t *testing.T) {
	t.Run("does not allow a cinema ID to change", func(t *testing.T) {
		cinemas := &testutil.FakeRepository[Cinema]{}
		service := CinemaScreenService{cinemas: cinemas}

		success, err := service.ReplaceCinema("cinema-1", Cinema{Id: "cinema-2"})

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrCriticalVal)
		assert.Empty(t, cinemas.ReplaceQueries)
	})

	t.Run("deletes a cinema when the repository reports a deleted record", func(t *testing.T) {
		cinemas := &testutil.FakeRepository[Cinema]{DeleteResult: &infra.DeleteResult{DeletedCount: 1}}
		service := CinemaScreenService{cinemas: cinemas}

		success, err := service.DeleteCinema("cinema-1")

		assert.NoError(t, err)
		assert.True(t, success)
		assert.Equal(t, []infra.Query{{"id": "cinema-1"}}, cinemas.DeleteQueries)
	})
}
