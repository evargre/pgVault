package restorations

import (
	"fmt"
	"net/http"

	restsvc "pgvault/internal/service/restorations"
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

type listResQueryData struct {
	Page int `query:"page" validate:"required,min=1"`
}

func (h *handlers) listRestorationsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	var queryData listResQueryData
	if err := c.Bind(&queryData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}
	if err := validate.Struct(&queryData); err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	params, err := defaultRestorationsParams(queryData.Page, 20)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	pagination, restorations, err := h.servs.RestorationsService.PaginateRestorations(ctx, params)
	if err != nil {
		return respondhtmx.ToastError(c, err.Error())
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, listRestorations(pagination, restorations),
	)
}

func defaultRestorationsParams(page, limit int) (restsvc.PaginateRestorationsParams, error) {
	return restsvc.PaginateRestorationsParamsFromFilters(
		execsvc.ExecutionPeriodFilter{Scope: "all"},
		page, limit,
		uuid.NullUUID{}, uuid.NullUUID{}, uuid.NullUUID{},
		"",
	)
}

func listRestorations(
	pagination paginateutil.PaginateResponse,
	restorations []dbgen.RestorationsServicePaginateRestorationsRow,
) nodx.Node {
	if len(restorations) < 1 {
		return component.EmptyResultsTr(component.EmptyResultsParams{
			Title:    "No restorations found",
			Subtitle: "Wait for the first restoration to appear here",
		})
	}

	trs := []nodx.Node{}
	for _, restoration := range restorations {
		trs = append(trs, nodx.Tr(
			nodx.Td(showRestorationButton(restoration)),
			nodx.Td(component.StatusBadge(restoration.Status)),
			nodx.Td(component.SpanText(restoration.BackupName)),
			nodx.Td(component.SpanText(func() string {
				if restoration.DatabaseName.Valid {
					return restoration.DatabaseName.String
				}
				return "Other database"
			}())),
			nodx.Td(component.SpanText(restoration.ExecutionID.String())),
			nodx.Td(component.SpanText(
				restoration.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
			)),
			nodx.Td(
				nodx.If(
					restoration.FinishedAt.Valid,
					component.SpanText(
						restoration.FinishedAt.Time.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
					),
				),
			),
			nodx.Td(
				nodx.If(
					restoration.FinishedAt.Valid,
					component.SpanText(
						restoration.FinishedAt.Time.Sub(restoration.StartedAt).String(),
					),
				),
			),
		))
	}

	if pagination.HasNextPage {
		trs = append(trs, nodx.Tr(
			htmx.HxGet(pathutil.BuildPath(fmt.Sprintf(
				"/dashboard/restorations/list?page=%d", pagination.NextPage,
			))),
			htmx.HxTrigger("intersect once"),
			htmx.HxSwap("afterend"),
		))
	}

	return component.RenderableGroup(trs)
}
