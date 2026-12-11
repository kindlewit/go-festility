package main

import (
	"github.com/gin-gonic/gin"
	"github.com/kindlewit/go-festility/src/api"
)

func main() {
	app := gin.Default()

	// TODO: add CORS middleware
	// services.Migrate()
	api.SetupRouter(app)

	app.Run()
}
