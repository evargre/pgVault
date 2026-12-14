package backups

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/integration/sftp"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/timeutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/layout"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	lucide "github.com/nodxdev/nodxgo-lucide"
)

// recentExecutionsLimit is how many executions the task page lists. The full
// history lives on the History page.
const recentExecutionsLimit = 20

func (h *handlers) detailPageHandler(c echo.Context) error {
	ctx := c.Request().Context()
	reqCtx := reqctx.GetCtx(c)

	backupID, err := uuid.Parse(c.Param("backupID"))
	if err != nil {
		return c.String(http.StatusBadRequest, err.Error())
	}

	backup, err := h.servs.BackupsService.GetBackupDetails(ctx, backupID)
	if err != nil {
		return c.String(http.StatusNotFound, "Backup task not found")
	}

	executions, err := h.servs.ExecutionsService.ListBackupExecutions(ctx, backupID)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	if len(executions) > recentExecutionsLimit {
		executions = executions[:recentExecutionsLimit]
	}

	return echoutil.RenderNodx(
		c, http.StatusOK, detailPage(reqCtx, backup, executions),
	)
}

func detailPage(
	reqCtx reqctx.Ctx,
	backup dbgen.BackupsServiceGetBackupDetailsRow,
	executions []dbgen.Execution,
) nodx.Node {
	content := []nodx.Node{
		nodx.Div(nodx.Id("backup-modal-root")),
		nodx.A(
			nodx.Href(pathutil.BuildPath("/dashboard/backups")),
			nodx.Class("text-sm text-base-content/50 hover:text-base-content"),
			component.SpanText("← Back to backup tasks"),
		),
		nodx.Div(
			nodx.Class("mt-2 flex flex-wrap items-start justify-between gap-3"),
			nodx.Div(
				nodx.Class("flex items-center gap-3"),
				component.IsActivePing(backup.IsActive),
				component.H1Text(backup.Name),
				nodx.If(backup.Tag != "", component.SpanText(backup.Tag)),
			),
			nodx.Div(
				nodx.Class("flex flex-none items-center gap-2"),
				component.OptionsDropdown(
					manualRunbutton(backup.ID),
					editBackupButton(backup.ID),
					duplicateBackupButton(backup.ID),
					deleteBackupButton(backup.ID),
				),
			),
		),

		nodx.Div(
			nodx.Class("mt-5 grid grid-cols-1 gap-4 desk:grid-cols-3"),
			sourceCard(backup),
			storageCard(backup),
			scheduleCard(backup),
		),

		component.CardBox(component.CardBoxParams{
			Class: "mt-4",
			Children: []nodx.Node{
				nodx.Div(
					nodx.Class("flex flex-wrap items-center justify-between gap-3"),
					component.H2Text("Recent executions"),
					nodx.A(
						nodx.Href(pathutil.BuildPath(fmt.Sprintf("/dashboard/executions?backup=%s&scope=all", backup.ID))),
						nodx.Class("btn btn-ghost btn-sm"),
						lucide.History(),
						component.SpanText("Full history"),
					),
				),
				recentExecutionsTable(executions),
			},
		}),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{
		Title: backup.Name,
		Body:  content,
	})
}

func cardTitle(icon func(children ...nodx.Node) nodx.Node, title string) nodx.Node {
	return nodx.Div(
		nodx.Class("mb-3 flex items-center gap-2 text-base-content/70"),
		icon(nodx.Class("size-4")),
		component.SpanText(title),
	)
}

// sourceCard shows what the task copies: a PostgreSQL database, remote files
// over SFTP, or both.
func sourceCard(backup dbgen.BackupsServiceGetBackupDetailsRow) nodx.Node {
	rows := []nodx.Node{
		infoRow("Database", component.SpanText(component.DatabaseLabel(backup.DatabaseName))),
	}
	if backup.SftpHost.Valid {
		rows = append(rows,
			infoRow("SFTP host", component.SpanText(fmt.Sprintf("%s:%d", backup.SftpHost.String, backup.SftpPort.Int32))),
			infoRow("SFTP user", component.SpanText(backup.SftpUser.String)),
			infoRow("Authentication", component.SpanText(backup.SftpAuthType.String)),
			nodx.Div(
				nodx.Class("pt-2 text-sm text-base-content/50"),
				component.SpanText("Remote paths"),
			),
			nodx.Ul(
				nodx.Class("font-mono text-xs space-y-1"),
				nodx.Map(sftp.SplitPaths(backup.SftpPaths.String), func(p string) nodx.Node {
					return nodx.Li(component.SpanText(p))
				}),
			),
		)
	}

	return component.CardBox(component.CardBoxParams{
		Children: []nodx.Node{
			cardTitle(lucide.Database, "Source"),
			nodx.Div(append([]nodx.Node{nodx.Class("space-y-2 text-sm")}, rows...)...),
		},
	})
}

func storageCard(backup dbgen.BackupsServiceGetBackupDetailsRow) nodx.Node {
	return component.CardBox(component.CardBoxParams{
		Children: []nodx.Node{
			cardTitle(lucide.HardDrive, "Storage"),
			nodx.Div(
				nodx.Class("space-y-2 text-sm"),
				infoRow("Destination", component.PrettyDestinationName(backup.IsLocal, backup.DestinationName)),
				infoRow("Folder", component.SpanText(backup.DestDir)),
			),
		},
	})
}

func scheduleCard(backup dbgen.BackupsServiceGetBackupDetailsRow) nodx.Node {
	retention := "Keep forever"
	if backup.RetentionDays > 0 {
		retention = fmt.Sprintf("%d days", backup.RetentionDays)
	}
	return component.CardBox(component.CardBoxParams{
		Children: []nodx.Node{
			cardTitle(lucide.Clock, "Schedule"),
			nodx.Div(
				nodx.Class("space-y-2 text-sm"),
				infoRow("Cron", component.SpanText(backup.CronExpression)),
				infoRow("Time zone", component.SpanText(backup.TimeZone)),
				infoRow("Retention", component.SpanText(retention)),
			),
		},
	})
}

// infoRow renders a label next to its value.
func infoRow(label string, value nodx.Node) nodx.Node {
	return nodx.Div(
		nodx.Class("flex items-center justify-between gap-4"),
		nodx.SpanEl(nodx.Class("text-base-content/50"), nodx.Text(label)),
		nodx.Div(nodx.Class("text-right font-medium break-all"), value),
	)
}

func recentExecutionsTable(executions []dbgen.Execution) nodx.Node {
	if len(executions) == 0 {
		return nodx.P(
			nodx.Class("py-6 text-center text-sm text-base-content/50"),
			nodx.Text("No executions yet. Run this backup now or wait for its schedule."),
		)
	}

	rows := make([]nodx.Node, 0, len(executions))
	for _, execution := range executions {
		rows = append(rows, nodx.Tr(
			nodx.Td(component.StatusBadge(execution.Status)),
			nodx.Td(component.SpanText(execution.StartedAt.Local().Format(timeutil.LayoutYYYYMMDDHHMMSSPretty))),
			nodx.Td(component.SpanText(executionDuration(execution.StartedAt, execution.FinishedAt))),
			nodx.Td(component.PrettyFileSize(execution.FileSize)),
		))
	}

	return nodx.Div(
		nodx.Class("overflow-x-auto"),
		nodx.Table(
			nodx.Class("table text-nowrap"),
			nodx.Thead(nodx.Tr(
				nodx.Th(component.SpanText("Status")),
				nodx.Th(component.SpanText("Started at")),
				nodx.Th(component.SpanText("Duration")),
				nodx.Th(component.SpanText("File size")),
			)),
			nodx.Tbody(component.RenderableGroup(rows)),
		),
	)
}

func executionDuration(started time.Time, finished sql.NullTime) string {
	if !finished.Valid {
		return "—"
	}
	return finished.Time.Sub(started).Round(time.Second).String()
}
