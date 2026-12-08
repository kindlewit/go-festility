package movie

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/constants"
	"github.com/stretchr/testify/assert"
)

func movieRouter(fake IService) *gin.Engine {
	service = fake
	router := gin.New()
	router.GET("/movie/:id", HandleGetMovie)
	return router
}

func TestHandleGetMovie(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() { service = MovieService{} })

	t.Run("returns a movie lookup failure without requesting directors", func(t *testing.T) {
		fake := &FakeMovieService{movieErr: constants.ErrNoSuchRecord}
		response := httptest.NewRecorder()
		movieRouter(fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/movie/42", nil))
		assert.Equal(t, http.StatusNotFound, response.Code)
		assert.Equal(t, constants.MsgNoSuchRecord, response.Body.String())
		assert.Equal(t, []string{"42"}, fake.movieCalls)
		assert.Empty(t, fake.directorCalls)
	})

	t.Run("returns a director lookup failure", func(t *testing.T) {
		fake := &FakeMovieService{movie: Movie{Id: 42}, directorErr: constants.ErrNoSuchRecord}
		response := httptest.NewRecorder()
		movieRouter(fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/movie/42", nil))
		assert.Equal(t, http.StatusNotFound, response.Code)
		assert.Equal(t, constants.MsgNoSuchRecord, response.Body.String())
		assert.Equal(t, []string{"42"}, fake.movieCalls)
		assert.Equal(t, []string{"42"}, fake.directorCalls)
	})

	t.Run("returns movie details with directors", func(t *testing.T) {
		fake := &FakeMovieService{movie: Movie{Id: 42, Title: "The Film"}, directors: []string{"Alice"}}
		response := httptest.NewRecorder()
		movieRouter(fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/movie/42", nil))
		assert.Equal(t, http.StatusOK, response.Code)
		assert.JSONEq(t, `{"id":42,"title":"The Film","directors":["Alice"],"original_title":"","date":"","year":"","tagline":"","synopsis":"","genres":null,"languages":null,"countries":null,"duration":0,"imdb_id":"","poster":""}`, response.Body.String())
		assert.Equal(t, []string{"42"}, fake.movieCalls)
		assert.Equal(t, []string{"42"}, fake.directorCalls)
	})
}
