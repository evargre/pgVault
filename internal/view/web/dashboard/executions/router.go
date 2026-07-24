package executions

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
	parent.GET("/list", h.listExecutionsHandler)
	parent.DELETE("/cleanup-today", h.cleanupTodayExecutionsHandler)
	parent.GET("/:executionID/details", h.executionDetailsHandler)
	parent.GET("/:executionID/download", h.downloadExecutionHandler)
	parent.DELETE("/:executionID", h.deleteExecutionHandler)
	parent.POST("/:executionID/retry", h.retryExecutionHandler)
	parent.POST("/:executionID/stop", h.stopExecutionHandler)
	parent.GET("/:executionID/restore-form", h.restoreExecutionFormHandler)
	parent.POST("/:executionID/restore", h.restoreExecutionHandler)
}
