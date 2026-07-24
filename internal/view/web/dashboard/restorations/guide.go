package restorations

import (
	"net/http"

	execsvc "pgvault/internal/service/executions"
	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/dashboard/filters"
	executionsui "pgvault/internal/view/web/dashboard/executions"
	"pgvault/internal/view/web/layout"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

type guideFilterData struct {
	Database string `query:"database"`
	Backup   string `query:"backup"`
}

func (h *handlers) guidePageHandler(c echo.Context) error {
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

	return echoutil.RenderNodx(c, http.StatusOK, guidePage(reqCtx, filter, databases, backups, executions))
}

func guideExecutionsParams(filter guideFilterData, page, limit int) (execsvc.PaginateExecutionsParams, error) {
	databaseFilter, err := filters.ParseOptionalUUID(filter.Database)
	if err != nil {
		return execsvc.PaginateExecutionsParams{}, err
	}
	backupFilter, err := filters.ParseOptionalUUID(filter.Backup)
	if err != nil {
		return execsvc.PaginateExecutionsParams{}, err
	}

	return execsvc.PaginateExecutionsParamsFromFilters(
		execsvc.ExecutionPeriodFilter{Scope: "all"},
		page, limit,
		databaseFilter, uuid.NullUUID{}, backupFilter,
		"success", "",
	)
}

func guidePage(
	reqCtx reqctx.Ctx,
	filter guideFilterData,
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	backups []dbgen.Backup,
	executions []dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	databaseOptions := []nodx.Node{
		nodx.Option(nodx.Value(""), nodx.Text("Select a database"), nodx.If(filter.Database == "", nodx.Selected(""))),
	}
	for _, db := range databases {
		databaseOptions = append(databaseOptions, nodx.Option(
			nodx.Value(db.ID.String()), nodx.Text(db.Name),
			nodx.If(filter.Database == db.ID.String(), nodx.Selected("")),
		))
	}

	backupOptions := []nodx.Node{
		nodx.Option(nodx.Value(""), nodx.Text("All backup tasks"), nodx.If(filter.Backup == "", nodx.Selected(""))),
	}
	for _, backup := range backups {
		if filter.Database != "" && backup.DatabaseID.String() != filter.Database {
			continue
		}
		backupOptions = append(backupOptions, nodx.Option(
			nodx.Value(backup.ID.String()), nodx.Text(backup.Name),
			nodx.If(filter.Backup == backup.ID.String(), nodx.Selected("")),
		))
	}

	content := []nodx.Node{
		component.SectionTabs(
			component.SectionTab{Label: "Executions", Href: pathutil.BuildPath("/dashboard/executions")},
			component.SectionTab{Label: "Restorations", Href: pathutil.BuildPath("/dashboard/restorations")},
			component.SectionTab{Label: "Guided restore", Href: pathutil.BuildPath("/dashboard/restorations/guide"), Active: true},
		),
		component.H1Text("Guided restore"),
		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Role("alert"),
					nodx.Class("alert alert-info mb-4"),
					lucide.Info(),
					nodx.Div(
						component.PText("Pick a database, optionally narrow by backup task, then restore a successful execution to an existing database or another target."),
					),
				),
				filters.BoostedGETForm(pathutil.BuildPath("/dashboard/restorations/guide"),
					nodx.Div(
						nodx.Class("grid gap-3 desk:grid-cols-2"),
						filters.NativeSelect("database", "Database", filter.Database, databaseOptions...),
						filters.NativeSelect("backup", "Backup task (optional)", filter.Backup, backupOptions...),
					),
					filters.ApplyBar(pathutil.BuildPath("/dashboard/restorations/guide")),
				),
				guideExecutionsTable(filter, executions),
			},
		}),
		executionsui.RestoreExecutionModal(),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Guided restore",
		Body:  content,
	})
}

func guideExecutionsTable(
	filter guideFilterData,
	executions []dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	if filter.Database == "" {
		return nodx.Div(
			nodx.Class("py-8 text-center text-base-content/60"),
			component.PText("Select a database to see restorable executions."),
		)
	}

	if len(executions) == 0 {
		return nodx.Div(
			nodx.Class("py-8 text-center text-base-content/60"),
			component.PText("No successful executions found for the current selection."),
		)
	}

	rows := []nodx.Node{}
	for _, execution := range executions {
		rows = append(rows, nodx.Tr(
			nodx.Td(component.SpanText(execution.BackupName)),
			nodx.Td(component.SpanText(execution.BackupTag)),
			nodx.Td(component.SpanText(
				execution.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty),
			)),
			nodx.Td(
				nodx.If(
					execution.FileSize.Valid,
					component.PrettyFileSize(execution.FileSize),
				),
			),
			nodx.Td(
				nodx.Div(
					nodx.Class("flex gap-1"),
					executionsui.RestoreExecutionActionButton(execution),
				),
			),
		))
	}

	return nodx.Div(
		nodx.Class("overflow-x-auto mt-4"),
		nodx.Table(
			nodx.Class("table text-nowrap"),
			nodx.Thead(
				nodx.Tr(
					nodx.Th(component.SpanText("Backup")),
					nodx.Th(component.SpanText("Group")),
					nodx.Th(component.SpanText("Executed at")),
					nodx.Th(component.SpanText("File size")),
					nodx.Th(component.SpanText("Actions")),
				),
			),
			nodx.Tbody(nodx.Group(rows...)),
		),
	)
}
