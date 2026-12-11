package movie

import (
	"errors"
	"net/http"
	"testing"

	"github.com/kindlewit/go-festility/src/constants"
	"github.com/stretchr/testify/assert"
)

const movieResponse = `{"id":42,"title":"The Film","original_title":"Le Film","release_date":"2023-05-12","overview":"A story","tagline":"Watch it","genres":[{"id":1,"name":"Drama"}],"spoken_languages":[{"iso_639_1":"fr","english_name":"French"}],"production_countries":[{"iso_3166_1":"FR","name":"France"}],"runtime":112,"imdb_id":"tt42","poster_path":"/poster.jpg"}`

func TestMovieServiceGetMovie(t *testing.T) {
	t.Run("returns request errors", func(t *testing.T) {
		requester := &fakeMovieRequester{err: constants.ErrNoSuchRecord}
		actual, err := (MovieService{gateway: requester}).GetMovie("42")
		assert.Equal(t, Movie{}, actual)
		assert.ErrorIs(t, err, constants.ErrNoSuchRecord)
		assert.Equal(t, []requestCall{{BASE_URL + "/movie/42", http.MethodGet}}, requester.calls)
	})
	t.Run("rejects malformed client data", func(t *testing.T) {
		requester := &fakeMovieRequester{data: []byte("{")}
		actual, err := (MovieService{gateway: requester}).GetMovie("42")
		assert.Equal(t, Movie{}, actual)
		assert.ErrorIs(t, err, constants.ErrApiParse)
	})
	t.Run("maps a mocked movie response", func(t *testing.T) {
		requester := &fakeMovieRequester{data: []byte(movieResponse)}
		actual, err := (MovieService{gateway: requester}).GetMovie("42")
		assert.NoError(t, err)
		assert.Equal(t, Movie{Id: 42, Title: "The Film", OriginalTitle: "Le Film", Date: "2023-05-12", Year: "2023", Synopsis: "A story", Tagline: "Watch it", Genres: []string{"Drama"}, Languages: []Language{{Iso: "FR", Name: "French"}}, Countries: []Country{{Iso: "FR", Name: "France"}}, Duration: 112, Imdb: "tt42", Poster: POSTER_URL + "/poster.jpg"}, actual)
		assert.Equal(t, []requestCall{{BASE_URL + "/movie/42", http.MethodGet}}, requester.calls)
	})
}

func TestMovieServiceGetDirector(t *testing.T) {
	t.Run("returns request errors", func(t *testing.T) {
		requester := &fakeMovieRequester{err: errors.New("request failed")}
		actual, err := (MovieService{gateway: requester}).GetDirector("42")
		assert.Nil(t, actual)
		assert.EqualError(t, err, "request failed")
	})
	t.Run("rejects malformed credits", func(t *testing.T) {
		actual, err := (MovieService{gateway: &fakeMovieRequester{data: []byte("{")}}).GetDirector("42")
		assert.Nil(t, actual)
		assert.ErrorIs(t, err, constants.ErrApiParse)
	})
	t.Run("selects directors from mocked credits", func(t *testing.T) {
		requester := &fakeMovieRequester{data: []byte(`{"crew":[{"name":"Editor","job":"Editor"},{"name":"Alice","job":"Director"},{"name":"Bob","job":"Director"}]}`)}
		actual, err := (MovieService{gateway: requester}).GetDirector("42")
		assert.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Bob"}, actual)
		assert.Equal(t, []requestCall{{BASE_URL + "/movie/42/credits", http.MethodGet}}, requester.calls)
	})
}

func TestMovieServiceSearchMovie(t *testing.T) {
	t.Run("returns request errors", func(t *testing.T) {
		requester := &fakeMovieRequester{err: constants.ErrApiFetch}
		actual, err := (MovieService{gateway: requester}).SearchMovie("Film")
		assert.Equal(t, Movie{}, actual)
		assert.ErrorIs(t, err, constants.ErrApiFetch)
	})
	t.Run("rejects malformed search data", func(t *testing.T) {
		actual, err := (MovieService{gateway: &fakeMovieRequester{data: []byte("{")}}).SearchMovie("Film")
		assert.Equal(t, Movie{}, actual)
		assert.ErrorIs(t, err, constants.ErrApiParse)
	})
	t.Run("maps a mocked search response", func(t *testing.T) {
		requester := &fakeMovieRequester{data: []byte(movieResponse)}
		actual, err := (MovieService{gateway: requester}).SearchMovie("Film")
		assert.NoError(t, err)
		assert.Equal(t, 42, actual.Id)
		assert.Equal(t, "The Film", actual.Title)
		assert.Equal(t, []requestCall{{BASE_URL + "/search/movie?query=Film", http.MethodGet}}, requester.calls)
	})
}
