package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

/*
Handles requests to index (/) endpoint.

The purpose of this endpoint is to ensure if the server is working,
and if the necessary services are up & running.
*/
func HandleIndex(c *gin.Context) {
	// TODO: check database connection
	var resp gin.H = gin.H{
		"timestamp": time.Now().Unix(),
		"success":   true,
		"message":   "Welcome to festility!",
		"endpoints": []string{
			"/movie/{id}",
			"/fest",
			"/fest/{id}",
			"/fest/{id}/schedule",
			"/fest/{id}/schedule/{sid}",
			"/cinema",
			"/cinema/{id}",
			"/cinema/{id}/screen",
		},
	}

	c.JSON(http.StatusOK, resp)
}
