package api

import (
	"pgvault/internal/service"
	"pgvault/internal/view/middleware"
	"github.com/labstack/echo/v4"
)

type handlers struct {
	servs *service.Service
}

func MountRouter(
	parent *echo.Group, mids *middleware.Middleware, servs *service.Service,
) {
	v1 := parent.Group("/v1")

	h := &handlers{
		servs: servs,
	}
	v1.GET("/health", h.healthHandler)
	v1.GET("/metrics", h.metricsHandler)
}
