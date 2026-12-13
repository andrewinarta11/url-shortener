package link

import (
	"github.com/gin-gonic/gin"

	"url-shortener/modules/link/contract"
	"url-shortener/modules/link/handler"
	"url-shortener/modules/link/service"
	"url-shortener/platform/clock"
)

type Module struct {
	Service *service.LinkService
	Handler *handler.HTTPHandler
}

func NewModule(
	storage contract.Storage,
	appClock clock.Clock,
	baseURL string,
) *Module {
	linkService := service.New(storage, appClock, baseURL)

	return &Module{
		Service: linkService,
		Handler: handler.New(linkService, baseURL),
	}
}

func (m *Module) RegisterRoutes(router gin.IRouter) {
	m.Handler.RegisterRoutes(router)
}
