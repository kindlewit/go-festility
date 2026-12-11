package api

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSetupRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetupRouter(router)

	var routes [][2]string
	for _, route := range router.Routes() {
		routes = append(routes, [2]string{route.Method, route.Path})
	}

	assert.ElementsMatch(t, [][2]string{
		{"GET", "/"},
		{"GET", "/movie/:id"},
		{"POST", "/fest"},
		{"GET", "/fest"},
		{"GET", "/fest/:id"},
		{"POST", "/fest/:id/schedule"},
		{"GET", "/fest/:id/schedule"},
		{"GET", "/fest/:id/schedule/:sid"},
		{"POST", "/cinema"},
		{"GET", "/cinema/:id"},
		{"POST", "/cinema/:id/screen"},
		{"GET", "/cinema/:id/screen"},
	}, routes)

	expectedHandlers := map[[2]string]string{
		{"GET", "/"}:                       "HandleIndex",
		{"GET", "/movie/:id"}:              ".HandleGetMovie",
		{"POST", "/fest"}:                  ".HandleCreateFest",
		{"GET", "/fest"}:                   ".HandleGetManyFestivals",
		{"GET", "/fest/:id"}:               ".HandleGetFest",
		{"POST", "/fest/:id/schedule"}:     ".HandleCreateSchedule",
		{"GET", "/fest/:id/schedule"}:      ".HandleGetDailySchedule",
		{"GET", "/fest/:id/schedule/:sid"}: ".HandleGetSchedule",
		{"POST", "/cinema"}:                ".HandleCreateCinema",
		{"GET", "/cinema/:id"}:             ".HandleGetCinema",
		{"POST", "/cinema/:id/screen"}:     ".HandleCreateCinemaScreens",
		{"GET", "/cinema/:id/screen"}:      ".HandleGetCinemaScreens",
	}
	for _, route := range router.Routes() {
		key := [2]string{route.Method, route.Path}
		assert.True(t, strings.HasSuffix(route.Handler, expectedHandlers[key]), "%s %s uses %s", route.Method, route.Path, route.Handler)
	}
}
