package administrators

import (
	"pgvault/internal/service"
	"pgvault/internal/view/middleware"
	"github.com/labstack/echo/v4"
)

type handlers struct{ servs *service.Service }

func MountRouter(parent *echo.Group, mids *middleware.Middleware, servs *service.Service) {
	h := &handlers{servs: servs}
	parent.GET("", h.indexPageHandler)
	parent.POST("", h.createAdministratorHandler)
	parent.DELETE("/:userID", h.deleteAdministratorHandler)
}
