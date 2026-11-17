package festival

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/constants"
)

var service IService = FestivalService{
	repo: repo,
}

// Handles request to create one festival.
func HandleCreateFest(c *gin.Context) {
	var body Fest
	var success bool
	var err error

	if err = c.BindJSON(&body); err != nil {
		c.String(http.StatusBadRequest, constants.MsgMissingFestParams)
		return
	}

	success, err = service.CreateFestival(body)
	if err != nil {
		constants.HandleError(c, err)
		return
	}
	if !success {
		c.String(http.StatusConflict, constants.MsgInconsistentId)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": body.Id})
}

// Handles request to get details of one festival.
func HandleGetFest(c *gin.Context) {
	festId := c.Param("id")

	resp, err := service.GetFestival(festId)
	if err != nil {
		constants.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
	return
}

func HandleGetManyFestivals(c *gin.Context) {
	var err error
	var resp []Fest

	var optionals []int64

	limit, err := strconv.ParseInt(c.Query("limit"), 10, 64)
	if err != nil {
		limit = constants.SlotPageLimit
	}
	optionals = append(optionals, limit)

	skip, err := strconv.ParseInt(c.Query("skip"), 10, 64)
	if err != nil {
		skip = 0
	}
	optionals = append(optionals, skip)

	resp, err = service.GetManyFestivals(optionals...)
	if err != nil {
		constants.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
	return
}
