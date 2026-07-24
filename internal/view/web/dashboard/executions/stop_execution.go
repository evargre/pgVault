package executions

import (
	"fmt"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func (h *handlers) stopExecutionHandler(c echo.Context) error {
	executionID, err := uuid.Parse(c.Param("executionID"))
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err = h.servs.ExecutionsService.StopExecution(c.Request().Context(), executionID); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	return respondhtmx.ToastSuccess(c, "Backup stop requested")
}

func stopExecutionButton(execution dbgen.ExecutionsServicePaginateExecutionsRow) nodx.Node {
	return nodx.If(execution.Status == "running",
		component.OptionsDropdownButton(
			htmx.HxPost(pathutil.BuildPath(fmt.Sprintf("/dashboard/executions/%s/stop", execution.ID))),
			htmx.HxConfirm("Stop this running backup? Any incomplete local file will be removed."),
			htmx.HxDisabledELT("this"),
			lucide.Square(), component.SpanText("Stop backup"),
		),
	)
}
