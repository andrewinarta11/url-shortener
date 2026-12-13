package handler

import "github.com/gin-gonic/gin"

const (
	apiPrefix      = "/api"
	apiVersion     = "/v1"
	linksPath      = "/links"
	statsPath      = "/stats"
	redirectPrefix = "/s"
	codeUrl        = "/:code"
)

func (h *HTTPHandler) RegisterRoutes(router gin.IRouter) {
	api := router.Group(apiPrefix)
	v1 := api.Group(apiVersion)

	h.registerAPIRoutes(v1)
	h.registerRedirectRoutes(router)
}

func (h *HTTPHandler) registerAPIRoutes(router gin.IRouter) {
	router.POST(linksPath, h.CreateLink)
	router.GET(statsPath+codeUrl, h.GetStats)
}

func (h *HTTPHandler) registerRedirectRoutes(router gin.IRouter) {
	redirect := router.Group(redirectPrefix)
	redirect.GET(codeUrl, h.RedirectLink)
}
