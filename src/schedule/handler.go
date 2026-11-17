package schedule

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/constants"
	infra "github.com/kindlewit/go-festility/src/infrastructure"
	"github.com/kindlewit/go-festility/src/utils"
)

var service IService = ScheduleSlotService{
	schedules: infra.MongoRepositoryFactory[Schedule](constants.TableSchedule),
	slots:     infra.MongoRepositoryFactory[Slot](constants.TableSlot),
}

// Handles request to create a schedule for an existing fest.
func HandleCreateSchedule(c *gin.Context) {
	var err error

	festId := c.Param("id")

	// Get slots from request body
	var body []Slot
	if err = c.ShouldBindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, "Request body not matching slot structure.")
		return
	}

	newScheduleId, err := service.CreateScheduleAggregate(festId, body)
	if newScheduleId == "" || err != nil {
		constants.HandleError(c, err)
		return
	}

	// Return success with newly generated schedule ID
	c.JSON(http.StatusCreated, gin.H{
		"schedule_id":     newScheduleId,
		"number_of_slots": len(body),
	})
}

// Handles request to fetch one schedule by schedule id.
func HandleGetSchedule(c *gin.Context) {
	var err error
	var resp ScheduleWithSlotsApiDto

	festId := c.Param("id")
	scheduleId := c.Param("sid")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1")) // Pagination
	limit, skip := utils.GetPaginationOptionsFromPage(page, constants.SlotPageLimit)

	resp, err = service.GetScheduleAggregate(festId, scheduleId, limit, skip)
	if err != nil {
		constants.HandleError(c, err)
		return
	}

	if page > 1 {
		resp.PrevPage = fmt.Sprintf("http://%s%s?page=%d", c.Request.Host, c.Request.URL.Path, page-1)
	}
	resp.NextPage = fmt.Sprintf("http://%s%s?page=%d", c.Request.Host, c.Request.URL.Path, 1+page)
	// TODO: custom schedule handler

	c.JSON(http.StatusOK, resp)
}

// Handles request to fetch default schedule for a particular date.
func HandleGetDailySchedule(c *gin.Context) {
	var err error
	var resp []Slot

	festId := c.Param("id")
	date := c.DefaultQuery("date", time.Now().Format(constants.DateInputFormat)) // Format: YYYY-MM-DD

	// TODO: make festival time-zone aware
	startOfDay, _ := time.Parse(time.RFC3339, date+"T00:00:00+05:30") // 00:00:00 IST in ISO
	endOfDay, _ := time.Parse(time.RFC3339, date+"T23:59:59+05:30")   // 23:59:59 IST in ISO
	startOfDayAsUnix := int(startOfDay.Unix())
	endOfDayAsUnix := int(endOfDay.Unix())

	resp, err = service.GetDefaultSchedule(festId, startOfDayAsUnix, endOfDayAsUnix)
	if err != nil {
		constants.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
	return
}
