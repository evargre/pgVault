package executions

import (
	"net/http"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/dashboard/filters"
	"pgvault/internal/view/web/layout"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	reqCtx := reqctx.GetCtx(c)
	ctx := c.Request().Context()

	var filter historyFilterData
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

	return echoutil.RenderNodx(c, http.StatusOK, indexPage(reqCtx, filter, databases, backups))
}

func indexPage(
	reqCtx reqctx.Ctx,
	filter historyFilterData,
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	backups []dbgen.Backup,
) nodx.Node {
	listURL := filters.ListURL(
		"/dashboard/executions/list", 1, filter.queryParams(),
	)

	databaseOptions := []nodx.Node{
		nodx.Option(
			nodx.Value(""), nodx.Text("All databases"),
			nodx.If(filter.Database == "", nodx.Selected("")),
		),
	}
	for _, db := range databases {
		databaseOptions = append(databaseOptions, nodx.Option(
			nodx.Value(db.ID.String()), nodx.Text(db.Name),
			nodx.If(filter.Database == db.ID.String(), nodx.Selected("")),
		))
	}

	backupOptions := []nodx.Node{
		nodx.Option(
			nodx.Value(""), nodx.Text("All backup tasks"),
			nodx.If(filter.Backup == "", nodx.Selected("")),
		),
	}
	for _, backup := range backups {
		if filter.Database != "" && (!backup.DatabaseID.Valid || backup.DatabaseID.UUID.String() != filter.Database) {
			continue
		}
		backupOptions = append(backupOptions, nodx.Option(
			nodx.Value(backup.ID.String()), nodx.Text(backup.Name),
			nodx.If(filter.Backup == backup.ID.String(), nodx.Selected("")),
		))
	}

	scope := filter.normalizedScope()
	content := []nodx.Node{
		nodx.Div(
			nodx.Class("flex flex-wrap items-center justify-between gap-2"),
			component.H1Text("History"),
			cleanupTodayExecutionsButton(),
		),
		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				filters.BoostedGETForm(pathutil.BuildPath("/dashboard/executions"),
					nodx.Div(
						nodx.Class("grid gap-3 desk:grid-cols-4"),
						filters.NativeSelect(
							"status", "Status", filter.normalizedStatus(),
							filters.StatusOptions(filter.normalizedStatus(), "All statuses", "success", "failed", "running")...,
						),
						filters.NativeSelect(
							"database", "Database", filter.Database, databaseOptions...,
						),
						filters.NativeSelect(
							"backup", "Backup task", filter.Backup, backupOptions...,
						),
						filters.NativeSelect(
							"scope", "Period", scope,
							filters.ScopeOptions(scope)...,
						),
					),
					filters.ApplyBar(pathutil.BuildPath("/dashboard/executions")),
				),
				nodx.Div(
					nodx.Class("overflow-x-auto"),
					nodx.Table(
						nodx.Class("table text-nowrap"),
						nodx.Thead(
							nodx.Tr(
								nodx.Th(nodx.Class("w-1")),
								nodx.Th(component.SpanText("Status")),
								nodx.Th(component.SpanText("Integrity")),
								nodx.Th(component.SpanText("Group")),
								nodx.Th(component.SpanText("Backup")),
								nodx.Th(component.SpanText("Database")),
								nodx.Th(component.SpanText("Destination")),
								nodx.Th(component.SpanText("Started at")),
								nodx.Th(component.SpanText("Finished at")),
								nodx.Th(component.SpanText("Duration")),
								nodx.Th(component.SpanText("File size")),
							),
						),
						nodx.Tbody(
							component.SkeletonTr(8),
							htmx.HxGet(pathutil.BuildPath(listURL)),
							htmx.HxTrigger("load, every 3s"),
						),
					),
				),
			},
		}),
		ExecutionDetailsModal(),
		RestoreExecutionModal(),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "History",
		Body:  content,
	})
}
