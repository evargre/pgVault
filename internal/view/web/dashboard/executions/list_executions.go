package executions

import (
	"fmt"
	"net/http"

	execsvc "pgvault/internal/service/executions"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/paginateutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/validate"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/respondhtmx"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
)

type listExecsQueryData struct {
	Page int `query:"page" validate:"required,min=1"`
}

func (h *handlers) listExecutionsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	var queryData listExecsQueryData
	if err := c.Bind(&queryData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&queryData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	params, err := defaultExecutionsParams(queryData.Page, 20)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	pagination, executions, err := h.servs.ExecutionsService.PaginateExecutions(ctx, params)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, listExecutions(pagination, executions),
	)
}

func defaultExecutionsParams(page, limit int) (execsvc.PaginateExecutionsParams, error) {
	return execsvc.PaginateExecutionsParamsFromFilters(
		execsvc.ExecutionPeriodFilter{Scope: "today"},
		page, limit,
		uuid.NullUUID{}, uuid.NullUUID{}, uuid.NullUUID{},
		"", "",
	)
}

func listExecutions(
	pagination paginateutil.PaginateResponse,
	executions []dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	if len(executions) < 1 {
		return component.EmptyResultsTr(component.EmptyResultsParams{
			Title:    "No executions found",
			Subtitle: "Wait for the first execution to appear here",
		})
	}

	trs := []nodx.Node{}
	for _, execution := range executions {
		trs = append(trs, nodx.Tr(
			nodx.Td(component.OptionsDropdown(
				showExecutionButton(execution),
				downloadExecutionButton(execution),
				retryExecutionButton(execution),
				stopExecutionButton(execution),
				restoreExecutionButton(execution),
			)),
			nodx.Td(executionStatusWithProgress(execution)),
			nodx.Td(integrityBadge(execution.IntegrityStatus)),
			nodx.Td(component.SpanText(execution.BackupTag)),
			nodx.Td(component.SpanText(execution.BackupName)),
			nodx.Td(component.SpanText(component.DatabaseLabel(execution.DatabaseName))),
			nodx.Td(component.PrettyDestinationName(
				execution.BackupIsLocal, execution.DestinationName,
			)),
			nodx.Td(component.SpanText(
				execution.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
			)),
			nodx.Td(
				nodx.If(
					execution.FinishedAt.Valid,
					component.SpanText(
						execution.FinishedAt.Time.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
					),
				),
			),
			nodx.Td(
				nodx.If(
					execution.FinishedAt.Valid,
					component.SpanText(
						execution.FinishedAt.Time.Sub(execution.StartedAt).String(),
					),
				),
			),
			nodx.Td(
				nodx.If(
					execution.FileSize.Valid,
					component.PrettyFileSize(execution.FileSize),
				),
			),
		))
	}

	if pagination.HasNextPage {
		trs = append(trs, nodx.Tr(
			htmx.HxGet(pathutil.BuildPath(fmt.Sprintf(
				"/dashboard/executions/list?page=%d", pagination.NextPage,
			))),
			htmx.HxTrigger("intersect once"),
			htmx.HxSwap("afterend"),
		))
	}

	return component.RenderableGroup(trs)
}
