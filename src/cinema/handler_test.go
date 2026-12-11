package cinema

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func cinemaRouter(t *testing.T, fake IService) *gin.Engine {
	t.Helper()
	original := service
	service = fake
	t.Cleanup(func() { service = original })

	router := gin.New()
	router.POST("/cinema", HandleCreateCinema)
	router.GET("/cinema/:id", HandleGetCinema)
	router.POST("/cinema/:id/screen", HandleCreateCinemaScreens)
	router.GET("/cinema/:id/screen", HandleGetCinemaScreens)
	return router
}

func TestHandleCreateCinema(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects an invalid body", func(t *testing.T) {
		router := cinemaRouter(t, &FakeCinemaService{})
		request := httptest.NewRequest(http.MethodPost, "/cinema", bytes.NewBufferString("{"))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "Required parameters missing: name/city.", response.Body.String())
	})

	t.Run("creates a cinema with the fake service", func(t *testing.T) {
		fake := &FakeCinemaService{CreateResult: true}
		router := cinemaRouter(t, fake)
		seed := Cinema{Name: "SPI Sathyam Cinemas", City: "Chennai", PlusCode: "3745+45 Chennai, Tamil Nadu, India"}
		body, err := json.Marshal(seed)
		if !assert.NoError(t, err) {
			return
		}
		request := httptest.NewRequest(http.MethodPost, "/cinema", bytes.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		assert.Equal(t, http.StatusCreated, response.Code)
		if !assert.Len(t, fake.CreateCalls, 1) {
			return
		}
		created := fake.CreateCalls[0]
		assert.NotEmpty(t, created.Id)
		assert.Equal(t, seed.Name, created.Name)
		assert.Equal(t, seed.City, created.City)
		assert.Equal(t, seed.PlusCode, created.PlusCode)
		assert.JSONEq(t, `{"id":"`+created.Id+`","name":"SPI Sathyam Cinemas"}`, response.Body.String())
	})
}

func TestHandleGetCinema(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects a null ID", func(t *testing.T) {
		fake := &FakeCinemaService{}
		router := cinemaRouter(t, fake)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cinema/null", nil))

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.JSONEq(t, `"Missing valid cinema id. Please check the parameter."`, response.Body.String())
		assert.Empty(t, fake.GetCalls)
	})

	t.Run("gets a cinema with the fake service", func(t *testing.T) {
		const cinemaID = "cinema-1"
		fake := &FakeCinemaService{GetResult: Cinema{
			Id: cinemaID, Name: "SPI Sathyam Cinemas", City: "Chennai",
			PlusCode: "3745+45 Chennai, Tamil Nadu, India",
		}}
		router := cinemaRouter(t, fake)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cinema/"+cinemaID, nil))

		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, []string{cinemaID}, fake.GetCalls)
		assert.JSONEq(t, `{"id":"cinema-1","name":"SPI Sathyam Cinemas","city":"Chennai","google_plus_code":"3745+45 Chennai, Tamil Nadu, India"}`, response.Body.String())
	})
}

func TestHandleCreateCinemaScreens(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects a missing cinema ID", func(t *testing.T) {
		fake := &FakeCinemaService{}
		router := cinemaRouter(t, fake)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/cinema/null/screen", nil))

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.JSONEq(t, `"Missing valid cinema id. Please check the parameter."`, response.Body.String())
		assert.Empty(t, fake.CreateScreensCalls)
	})

	t.Run("rejects an invalid body", func(t *testing.T) {
		fake := &FakeCinemaService{}
		router := cinemaRouter(t, fake)
		request := httptest.NewRequest(http.MethodPost, "/cinema/cinema-1/screen", bytes.NewBufferString("{"))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "Request body is of invalid structure.", response.Body.String())
		assert.Empty(t, fake.CreateScreensCalls)
	})

	t.Run("creates screens with the fake service", func(t *testing.T) {
		const cinemaID = "cinema-1"
		fake := &FakeCinemaService{CreateScreensResult: true}
		router := cinemaRouter(t, fake)
		request := httptest.NewRequest(http.MethodPost, "/cinema/"+cinemaID+"/screen", bytes.NewBufferString(`[{"name":"Screen 1","cinema_id":"ignored"},{"name":"Screen 2"}]`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		assert.Equal(t, http.StatusOK, response.Code)
		assert.JSONEq(t, `{"cinema_id":"cinema-1","number_of_screens":2}`, response.Body.String())
		if !assert.Len(t, fake.CreateScreensCalls, 1) || !assert.Len(t, fake.CreateScreensCalls[0], 2) {
			return
		}
		for _, screen := range fake.CreateScreensCalls[0] {
			assert.Equal(t, cinemaID, screen.CinemaId)
			assert.NotEmpty(t, screen.Id)
		}
		assert.Equal(t, "Screen 1", fake.CreateScreensCalls[0][0].Name)
		assert.Equal(t, "Screen 2", fake.CreateScreensCalls[0][1].Name)
	})
}

func TestHandleGetCinemaScreens(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects a null cinema ID", func(t *testing.T) {
		fake := &FakeCinemaService{}
		router := cinemaRouter(t, fake)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cinema/null/screen", nil))

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.JSONEq(t, `"Missing valid cinema id. Please check the parameter."`, response.Body.String())
		assert.Empty(t, fake.GetScreensCalls)
	})

	t.Run("gets screens with the fake service", func(t *testing.T) {
		const cinemaID = "cinema-1"
		fake := &FakeCinemaService{GetScreensResult: []Screen{{Id: "screen-1", Name: "Screen 1", CinemaId: cinemaID}}}
		router := cinemaRouter(t, fake)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/cinema/"+cinemaID+"/screen", nil))

		assert.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, []string{cinemaID}, fake.GetScreensCalls)
		assert.JSONEq(t, `[{"id":"screen-1","name":"Screen 1","cinema_id":"cinema-1"}]`, response.Body.String())
	})
}
