package movie

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/constants"
)

var gateway IHttpMovieGateway = MovieGateway{}
var service IService = MovieService{
	gateway: gateway,
}

// Handles requests to get one movie.
func HandleGetMovie(c *gin.Context) {
	id := c.Param("id")

	movie, err := service.GetMovie(id)
	if err != nil {
		constants.HandleError(c, err)
		return
	}

	dirs, err := service.GetDirector(id)
	if err != nil {
		constants.HandleError(c, err)
		return
	}
	movie.Directors = dirs

	c.JSON(http.StatusOK, movie)
}
