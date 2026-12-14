package restorations

import (
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	executionsui "pgvault/internal/view/web/dashboard/executions"
	"pgvault/internal/view/web/layout"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	reqCtx := reqctx.GetCtx(c)
	ctx := c.Request().Context()

	var filter guideFilterData
	if err := c.Bind(&filter); err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}

	databases, err := h.servs.DatabasesService.GetAllDatabases(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	backups, err := h.servs.BackupsService.GetAllBackups(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	var executions []dbgen.ExecutionsServicePaginateExecutionsRow
	if filter.Database != "" {
		params, err := guideExecutionsParams(filter, 1, 50)
		if err != nil {
			return c.String(http.StatusBadRequest, "Invalid filter value")
		}
		_, executions, err = h.servs.ExecutionsService.PaginateExecutions(ctx, params)
		if err != nil {
			return c.String(http.StatusInternalServerError, err.Error())
		}
	}

	return echoutil.RenderNodx(c, http.StatusOK, indexPage(reqCtx, filter, databases, backups, executions))
}

// guideRedirectHandler keeps the former guided restore address working.
func (h *handlers) guideRedirectHandler(c echo.Context) error {
	target := pathutil.BuildPath("/dashboard/restorations")
	if query := c.Request().URL.RawQuery; query != "" {
		target += "?" + query
	}
	return c.Redirect(http.StatusFound, target)
}

func indexPage(
	reqCtx reqctx.Ctx,
	filter guideFilterData,
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	backups []dbgen.Backup,
	executions []dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	content := []nodx.Node{
		component.H1Text("Restore"),
		guideSection(filter, databases, backups, executions),
		component.H2Text("Restore history"),
		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Class("overflow-x-auto"),
					nodx.Table(
						nodx.Class("table text-nowrap"),
						nodx.Thead(
							nodx.Tr(
								nodx.Th(nodx.Class("w-1")),
								nodx.Th(component.SpanText("Status")),
								nodx.Th(component.SpanText("Backup")),
								nodx.Th(component.SpanText("Database")),
								nodx.Th(component.SpanText("Execution")),
								nodx.Th(component.SpanText("Started at")),
								nodx.Th(component.SpanText("Finished at")),
								nodx.Th(component.SpanText("Duration")),
							),
						),
						nodx.Tbody(
							component.SkeletonTr(8),
							htmx.HxGet(pathutil.BuildPath("/dashboard/restorations/list?page=1")),
							htmx.HxTrigger("load"),
						),
					),
				),
			},
		}),
		RestorationDetailsModal(),
		executionsui.RestoreExecutionModal(),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Restore",
		Body:  content,
	})
}
