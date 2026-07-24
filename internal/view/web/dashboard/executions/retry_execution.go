package executions

import (
	"context"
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

func (h *handlers) retryExecutionHandler(c echo.Context) error {
	executionID, err := uuid.Parse(c.Param("executionID"))
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	go func() {
		_ = h.servs.ExecutionsService.RetryExecution(context.Background(), executionID)
	}()

	return respondhtmx.ToastSuccess(c, "Backup retry started")
}

func retryExecutionButton(execution dbgen.ExecutionsServicePaginateExecutionsRow) nodx.Node {
	return nodx.If(
		execution.Status == "failed",
		component.OptionsDropdownButton(
			htmx.HxPost(pathutil.BuildPath(fmt.Sprintf(
				"/dashboard/executions/%s/retry", execution.ID,
			))),
			htmx.HxDisabledELT("this"),
			lucide.RefreshCw(),
			component.SpanText("Retry backup"),
		),
	)
}
