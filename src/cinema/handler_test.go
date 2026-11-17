package cinema

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func cinemaValidationRouter() *gin.Engine {
	router := gin.New()
	router.POST("/cinemas", HandleCreateCinema)
	router.GET("/cinemas/:id", HandleGetCinema)
	router.POST("/cinemas/:id/screens", HandleCreateCinemaScreens)
	router.GET("/cinemas/:id/screens", HandleGetCinemaScreens)
	return router
}

func TestCinemaHandlersRejectInvalidRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("create cinema requires a valid JSON body", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/cinemas", bytes.NewBufferString("{"))
		request.Header.Set("Content-Type", "application/json")

		cinemaValidationRouter().ServeHTTP(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "Required parameters missing: name/city.", response.Body.String())
	})

	t.Run("get cinema rejects a null ID", func(t *testing.T) {
		response := httptest.NewRecorder()

		cinemaValidationRouter().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cinemas/null", nil))

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.JSONEq(t, `"Missing valid cinema id. Please check the parameter."`, response.Body.String())
	})

	t.Run("create cinema screens rejects a missing cinema ID", func(t *testing.T) {
		response := httptest.NewRecorder()

		cinemaValidationRouter().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/cinemas/null/screens", nil))

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.JSONEq(t, `"Missing valid cinema id. Please check the parameter."`, response.Body.String())
	})

	t.Run("create cinema screens rejects an invalid JSON body", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/cinemas/cinema-1/screens", bytes.NewBufferString("{"))
		request.Header.Set("Content-Type", "application/json")

		cinemaValidationRouter().ServeHTTP(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "Request body is of invalid structure.", response.Body.String())
	})

	t.Run("get cinema screens rejects a null cinema ID", func(t *testing.T) {
		response := httptest.NewRecorder()

		cinemaValidationRouter().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cinemas/null/screens", nil))

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.JSONEq(t, `"Missing valid cinema id. Please check the parameter."`, response.Body.String())
	})
}
