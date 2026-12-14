package backups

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
	parent.GET("/list", h.listBackupsHandler)
	parent.GET("/create-form", h.createBackupFormHandler)
	parent.GET("/:backupID", h.detailPageHandler)
	parent.GET("/:backupID/edit-form", h.editBackupFormHandler)
	parent.POST("", h.createBackupHandler)
	parent.DELETE("/:backupID", h.deleteBackupHandler)
	parent.POST("/:backupID/edit", h.editBackupHandler)
	parent.POST("/:backupID/run", h.manualRunHandler)
	parent.POST("/:backupID/duplicate", h.duplicateBackupHandler)
	parent.POST("/bulk-action", h.bulkActionHandler)
	parent.POST("/bulk-update", h.bulkUpdateHandler)
	parent.GET("/bulk-destination-field", h.bulkDestinationFieldHandler)
	parent.GET("/export", h.exportConfigurationsHandler)
	parent.POST("/import", h.importConfigurationsHandler)
}
