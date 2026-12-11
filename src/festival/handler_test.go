package festival

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/constants"
	"github.com/stretchr/testify/assert"
)

func festivalRouter(fake IService) *gin.Engine {
	service = fake
	router := gin.New()
	router.POST("/festivals", HandleCreateFest)
	router.GET("/festivals/:id", HandleGetFest)
	router.GET("/festivals", HandleGetManyFestivals)
	return router
}

func TestHandleCreateFest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects an invalid body", func(t *testing.T) {
		router := festivalRouter(&FakeFestivalService{})
		request := httptest.NewRequest(http.MethodPost, "/festivals", bytes.NewBufferString("{"))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()

		router.ServeHTTP(response, request)

		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, constants.MsgMissingFestParams, response.Body.String())
	})

	t.Run("creates a festival with the fake service", func(t *testing.T) {
		fake := &FakeFestivalService{CreateResult: true}
		router := festivalRouter(fake)
		fest := Fest{Id: "a", Name: "A", From: 1, To: 2}
		body, err := json.Marshal(fest)
		assert.NoError(t, err)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/festivals", bytes.NewReader(body)))

		assert.Equal(t, http.StatusCreated, response.Code)
		assert.JSONEq(t, `{"id":"a"}`, response.Body.String())
		assert.Equal(t, []Fest{fest}, fake.CreateCalls)
	})

	t.Run("reports an inconsistent insert", func(t *testing.T) {
		router := festivalRouter(&FakeFestivalService{})
		body := []byte(`{"id":"a","name":"A","from_date":1,"to_date":2}`)
		response := httptest.NewRecorder()

		router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/festivals", bytes.NewReader(body)))

		assert.Equal(t, http.StatusConflict, response.Code)
		assert.Equal(t, constants.MsgInconsistentId, response.Body.String())
	})
}

func TestHandleGetFest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fake := &FakeFestivalService{GetResult: Fest{Id: "a", Name: "A", From: 1, To: 2}}
	router := festivalRouter(fake)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/festivals/a", nil))

	assert.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `{"id":"a","name":"A","from_date":1,"to_date":2,"url":""}`, response.Body.String())
	assert.Equal(t, []string{"a"}, fake.GetCalls)
}

func TestHandleGetManyFestivals(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fake := &FakeFestivalService{ManyResult: []Fest{{Id: "a"}}}
	router := festivalRouter(fake)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/festivals?limit=20&skip=5", nil))

	assert.Equal(t, http.StatusOK, response.Code)
	assert.JSONEq(t, `[{"id":"a","name":"","from_date":0,"to_date":0,"url":""}]`, response.Body.String())
	assert.Equal(t, [][]int64{{20, 5}}, fake.ManyCalls)
}
