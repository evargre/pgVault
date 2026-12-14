package archives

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
	lucide "github.com/nodxdev/nodxgo-lucide"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	reqCtx := reqctx.GetCtx(c)
	ctx := c.Request().Context()

	var filter archivesFilterData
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

	return echoutil.RenderNodx(
		c, http.StatusOK, indexPage(reqCtx, filter, databases, backups),
	)
}

func indexPage(
	reqCtx reqctx.Ctx,
	filter archivesFilterData,
	databases []dbgen.DatabasesServiceGetAllDatabasesRow,
	backups []dbgen.Backup,
) nodx.Node {
	scope := filter.normalizedScope()
	listURL := filters.ListURL(
		"/dashboard/archives/list", 1, archivesListQueryParams(filter),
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

	content := []nodx.Node{
		ActivitySectionTabs("archives"),
		component.H1Text("Backup archives"),
		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Role("alert"),
					nodx.Class("alert alert-info mb-4"),
					lucide.Info(),
					nodx.Div(
						component.PText(
							"Browse successful backups by database and download the ZIP archive for manual restore (for example with pgAdmin or pg_restore).",
						),
					),
				),
				filters.BoostedGETForm(pathutil.BuildPath("/dashboard/archives"),
					nodx.Div(
						nodx.Class("grid gap-3 desk:grid-cols-3"),
						filters.NativeSelect(
							"database", "Database", filter.Database, databaseOptions...,
						),
						filters.NativeSelect(
							"backup", "Backup task (optional)", filter.Backup, backupOptions...,
						),
						filters.NativeSelect(
							"scope", "Period", scope,
							filters.ScopeOptions(scope)...,
						),
					),
					filters.ApplyBar(pathutil.BuildPath("/dashboard/archives")),
				),
				nodx.Div(
					nodx.Class("overflow-x-auto"),
					nodx.Table(
						nodx.Class("table text-nowrap"),
						nodx.Thead(archivesTableHead(filter.Database == "")),
						nodx.Tbody(
							component.SkeletonTr(6),
							htmx.HxGet(pathutil.BuildPath(listURL)),
							htmx.HxTrigger("load"),
						),
					),
				),
			},
		}),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: "Backup archives",
		Body:  content,
	})
}