package festival

import (
	"errors"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/infrastructure/testutil"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestCreateFestival(t *testing.T) {
	fest := Fest{Id: "melbourne", Name: "Melbourne International Film Festival", From: 1, To: 2}

	t.Run("inserts a festival after confirming its ID is unused", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{InsertResult: &infra.InsertResult{ID: "mongo-id"}}
		success, err := (FestivalService{repo: repository}).CreateFestival(fest)

		assert.NoError(t, err)
		assert.True(t, success)
		assert.Equal(t, []infra.Query{{"id": fest.Id}}, repository.CountQueries)
		assert.Equal(t, []interface{}{fest}, repository.InsertCalls)
	})

	t.Run("rejects duplicate IDs without inserting", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{CountResult: 1}
		success, err := (FestivalService{repo: repository}).CreateFestival(fest)

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrDuplicateRecord)
		assert.Empty(t, repository.InsertCalls)
	})

	t.Run("maps repository failures", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{CountErr: errors.New("database unavailable")}
		success, err := (FestivalService{repo: repository}).CreateFestival(fest)

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})

	t.Run("does not panic when insertion fails", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{InsertErr: errors.New("write failed")}
		success, err := (FestivalService{repo: repository}).CreateFestival(fest)

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})

	t.Run("rejects an empty insertion result", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{}
		success, err := (FestivalService{repo: repository}).CreateFestival(fest)

		assert.False(t, success)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
}

func TestGetFestival(t *testing.T) {
	fest := Fest{Id: "sundance", Name: "Sundance Film Fest", From: 3, To: 4}

	t.Run("retrieves by festival ID", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{RetrieveResult: &fest}
		actual, err := (FestivalService{repo: repository}).GetFestival(fest.Id)

		assert.NoError(t, err)
		assert.Equal(t, fest, actual)
		assert.Equal(t, []infra.Query{{"id": fest.Id}}, repository.RetrieveQueries)
	})

	t.Run("maps missing records", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{RetrieveErr: errors.New("mongo: no documents in result")}
		_, err := (FestivalService{repo: repository}).GetFestival("missing")

		assert.ErrorIs(t, err, constants.ErrNoSuchRecord)
	})
}

func TestGetManyFestivals(t *testing.T) {
	t.Run("retrieves paginated festival records", func(t *testing.T) {
		cursor := &testutil.FakeCursor{Values: []interface{}{Fest{Id: "a"}, Fest{Id: "b"}}, Index: -1}
		repository := &testutil.FakeRepository[Fest]{RetrieveManyResult: cursor}

		docs, err := (FestivalService{repo: repository}).GetManyFestivals(25, 10)

		assert.NoError(t, err)
		assert.Equal(t, []Fest{{Id: "a"}, {Id: "b"}}, docs)
		assert.Equal(t, []infra.Query{{}}, repository.RetrieveManyQueries)
		opts := repository.RetrieveManyOpts[0].(*options.FindOptions)
		if !assert.NotNil(t, opts.Limit) || !assert.NotNil(t, opts.Skip) {
			return
		}
		assert.Equal(t, int64(25), *opts.Limit)
		assert.Equal(t, int64(10), *opts.Skip)
	})

	t.Run("maps repository failures", func(t *testing.T) {
		repository := &testutil.FakeRepository[Fest]{RetrieveManyErr: errors.New("query failed")}
		docs, err := (FestivalService{repo: repository}).GetManyFestivals()

		assert.Nil(t, docs)
		assert.ErrorIs(t, err, constants.ErrMongo)
	})
}
