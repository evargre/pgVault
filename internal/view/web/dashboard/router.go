package dashboard

import (
	"net/http"

	"pgvault/internal/service"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/middleware"
	"pgvault/internal/view/web/dashboard/administrators"
	"pgvault/internal/view/web/dashboard/backups"
	"pgvault/internal/view/web/dashboard/databases"
	"pgvault/internal/view/web/dashboard/destinations"
	"pgvault/internal/view/web/dashboard/executions"
	"pgvault/internal/view/web/dashboard/profile"
	"pgvault/internal/view/web/dashboard/restorations"
	"pgvault/internal/view/web/dashboard/summary"
	"pgvault/internal/view/web/dashboard/webhooks"
	"github.com/labstack/echo/v4"
)

func MountRouter(
	parent *echo.Group, mids *middleware.Middleware, servs *service.Service,
) {

	summary.MountRouter(parent.Group(""), mids, servs)
	databases.MountRouter(parent.Group("/databases"), mids, servs)
	destinations.MountRouter(parent.Group("/destinations"), mids, servs)
	backups.MountRouter(parent.Group("/backups"), mids, servs)
	administrators.MountRouter(parent.Group("/administrators"), mids, servs)
	executions.MountRouter(parent.Group("/executions"), mids, servs)

	// Backup archives were merged into the history page; keep old links working.
	parent.GET("/archives", func(c echo.Context) error {
		query := c.Request().URL.Query()
		if query.Get("status") == "" {
			query.Set("status", "success")
		}
		return c.Redirect(http.StatusFound, pathutil.BuildPath("/dashboard/executions?"+query.Encode()))
	})
	restorations.MountRouter(parent.Group("/restorations"), mids, servs)
	webhooks.MountRouter(parent.Group("/webhooks"), mids, servs)
	profile.MountRouter(parent.Group("/profile"), mids, servs)
}
