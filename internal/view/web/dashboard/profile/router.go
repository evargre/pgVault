package profile

import (
	"pgvault/internal/service"
	"pgvault/internal/view/middleware"
	"github.com/labstack/echo/v4"
)

type handlers struct {
	servs *service.Service
}

func newHandlers(servs *service.Service) *handlers {
	return &handlers{servs: servs}
}

func MountRouter(
	parent *echo.Group, mids *middleware.Middleware, servs *service.Service,
) {
	h := newHandlers(servs)

	parent.GET("", h.indexPageHandler)
	parent.POST("", h.updateUserHandler)
	parent.GET("/2fa/setup", h.setupTOTPHandler)
	parent.POST("/2fa", h.enableTOTPHandler)
	parent.DELETE("/2fa", h.disableTOTPHandler)
}
