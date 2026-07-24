package executions

import (
	"fmt"

	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func (h *handlers) cleanupTodayExecutionsHandler(c echo.Context) error {
	deleted, err := h.servs.ExecutionsService.CleanupTodayExecutions(c.Request().Context())
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.AlertWithRefresh(c, fmt.Sprintf("Cleanup completed: %d execution(s) deleted", deleted))
}

func cleanupTodayExecutionsButton() nodx.Node {
	return nodx.Button(
		htmx.HxDelete(pathutil.BuildPath("/dashboard/executions/cleanup-today")),
		htmx.HxDisabledELT("this"),
		htmx.HxConfirm("Delete today's failed executions and duplicate successful executions? Only the newest successful execution for each database will be kept. Backup files will also be permanently deleted."),
		nodx.Class("btn btn-outline"),
		component.SpanText("Clean up today's executions"),
		lucide.Trash(),
	)
}
