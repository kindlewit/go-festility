package schedule

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/constants"
	"github.com/stretchr/testify/assert"
)

func scheduleRouter(t *testing.T, fake IService) *gin.Engine {
	t.Helper()
	previous := service
	service = fake
	t.Cleanup(func() { service = previous })
	router := gin.New()
	router.POST("/fest/:id/schedule", HandleCreateSchedule)
	router.GET("/fest/:id/schedule", HandleGetDailySchedule)
	router.GET("/fest/:id/schedule/:sid", HandleGetSchedule)
	return router
}

func TestHandleCreateSchedule(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("rejects malformed slot data without calling the service", func(t *testing.T) {
		fake := &FakeScheduleService{}
		request := httptest.NewRequest(http.MethodPost, "/fest/fest-1/schedule", bytes.NewBufferString(`[{"slot_type":"movie"}]`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, request)
		assert.Equal(t, http.StatusBadRequest, response.Code)
		assert.Equal(t, "Request body not matching slot structure.", response.Body.String())
		assert.Empty(t, fake.CreateCalls)
	})

	t.Run("returns a service failure", func(t *testing.T) {
		fake := &FakeScheduleService{CreateErr: constants.ErrMongo}
		request := httptest.NewRequest(http.MethodPost, "/fest/fest-1/schedule", bytes.NewBufferString(`[{"slot_type":"movie","screen_id":"screen-1"}]`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, request)
		assert.Equal(t, http.StatusInternalServerError, response.Code)
		assert.Equal(t, constants.MsgDatabaseFailure, response.Body.String())
		assert.Equal(t, []createScheduleCall{{"fest-1", []Slot{{Type: "movie", ScreenId: "screen-1"}}}}, fake.CreateCalls)
	})

	t.Run("creates a schedule from valid slots", func(t *testing.T) {
		fake := &FakeScheduleService{CreateResult: "schedule-1"}
		request := httptest.NewRequest(http.MethodPost, "/fest/fest-1/schedule", bytes.NewBufferString(`[{"slot_type":"movie","screen_id":"screen-1"},{"slot_type":"interview","screen_id":"screen-2"}]`))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, request)
		assert.Equal(t, http.StatusCreated, response.Code)
		assert.JSONEq(t, `{"schedule_id":"schedule-1","number_of_slots":2}`, response.Body.String())
		assert.Equal(t, []createScheduleCall{{"fest-1", []Slot{{Type: "movie", ScreenId: "screen-1"}, {Type: "interview", ScreenId: "screen-2"}}}}, fake.CreateCalls)
	})
}

func TestHandleGetSchedule(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns a missing schedule error", func(t *testing.T) {
		fake := &FakeScheduleService{GetErr: constants.ErrNoSuchRecord}
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/fest/fest-1/schedule/schedule-1", nil))
		assert.Equal(t, http.StatusNotFound, response.Code)
		assert.Equal(t, constants.MsgNoSuchRecord, response.Body.String())
		assert.Equal(t, []getScheduleCall{{"fest-1", "schedule-1", []int64{int64(constants.SlotPageLimit), 0}}}, fake.GetCalls)
	})

	t.Run("returns a paged schedule with links", func(t *testing.T) {
		fake := &FakeScheduleService{GetResult: ScheduleWithSlotsApiDto{Id: "schedule-1", Fest: "fest-1", Slots: []Slot{{Id: "slot-1"}}, TotalNumOfSlots: 9}}
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/fest/fest-1/schedule/schedule-1?page=2", nil))
		assert.Equal(t, http.StatusOK, response.Code)
		var body ScheduleWithSlotsApiDto
		assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
		assert.Equal(t, fake.GetResult.Id, body.Id)
		assert.Equal(t, fake.GetResult.Fest, body.Fest)
		assert.Equal(t, fake.GetResult.Slots, body.Slots)
		assert.Equal(t, int64(9), body.TotalNumOfSlots)
		assert.Equal(t, "http://example.com/fest/fest-1/schedule/schedule-1?page=1", body.PrevPage)
		assert.Equal(t, "http://example.com/fest/fest-1/schedule/schedule-1?page=3", body.NextPage)
		assert.Equal(t, []getScheduleCall{{"fest-1", "schedule-1", []int64{int64(constants.SlotPageLimit), int64(constants.SlotPageLimit)}}}, fake.GetCalls)
	})
}

func TestHandleGetDailySchedule(t *testing.T) {
	gin.SetMode(gin.TestMode)
	start, err := time.Parse(time.RFC3339, "2026-12-08T00:00:00+05:30")
	if !assert.NoError(t, err) {
		return
	}
	end, err := time.Parse(time.RFC3339, "2026-12-08T23:59:59+05:30")
	if !assert.NoError(t, err) {
		return
	}
	wantCall := []getDailyScheduleCall{{"fest-1", int(start.Unix()), int(end.Unix())}}

	t.Run("returns a missing default schedule error", func(t *testing.T) {
		fake := &FakeScheduleService{DailyErr: constants.ErrNoDefaultSchedule}
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/fest/fest-1/schedule?date=2026-12-08", nil))
		assert.Equal(t, http.StatusNotFound, response.Code)
		assert.Equal(t, constants.MsgNoSchedule, response.Body.String())
		assert.Equal(t, wantCall, fake.DailyCalls)
	})

	t.Run("returns slots for the requested date", func(t *testing.T) {
		fake := &FakeScheduleService{DailyResult: []Slot{{Id: "slot-1", Type: "movie", ScreenId: "screen-1"}}}
		response := httptest.NewRecorder()
		scheduleRouter(t, fake).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/fest/fest-1/schedule?date=2026-12-08", nil))
		assert.Equal(t, http.StatusOK, response.Code)
		var body []Slot
		assert.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
		assert.Equal(t, fake.DailyResult, body)
		assert.Equal(t, wantCall, fake.DailyCalls)
	})
}
