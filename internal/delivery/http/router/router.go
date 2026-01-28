package router

import (
	"{{MODULE_PATH}}/internal/delivery/http/handler"
	"github.com/gin-gonic/gin"
)

func SetupRouter(exampleHandler *handler.ExampleHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", exampleHandler.Health)

	return r
}
