package httpapi

import (
	"github.com/gin-gonic/gin"

	"url-shortener/modules/link"
	"url-shortener/platform/http/middleware"
)

func NewRouter(linkModule *link.Module) *gin.Engine {
	router := gin.New()

	router.Use(
		gin.Recovery(),
		middleware.ProcessingTime(),
		middleware.Logging(),
	)

	linkModule.RegisterRoutes(router)

	return router
}
