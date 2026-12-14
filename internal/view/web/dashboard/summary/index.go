package summary

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"pgvault/internal/database/dbgen"
	destinationservice "pgvault/internal/service/destinations"
	executionservice "pgvault/internal/service/executions"
	"pgvault/internal/util/echoutil"
	"pgvault/internal/util/pathutil"
	"pgvault/internal/util/strutil"
	"pgvault/internal/view/reqctx"
	"pgvault/internal/view/web/component"
	"pgvault/internal/view/web/layout"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	nodx "github.com/nodxdev/nodxgo"
	htmx "github.com/nodxdev/nodxgo-htmx"
)

func (h *handlers) indexPageHandler(c echo.Context) error {
	ctx := c.Request().Context()
	reqCtx := reqctx.GetCtx(c)

	executionsQty, err := h.servs.ExecutionsService.GetExecutionsQty(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	hourlyStats, err := h.servs.ExecutionsService.GetTodayHourlyStats(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	pendingDatabases, err := h.servs.ExecutionsService.ListDatabasesPendingToday(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	_, recentExecutions, err := h.servs.ExecutionsService.PaginateExecutions(
		ctx,
		executionservice.PaginateExecutionsParams{Page: 1, Limit: 5},
	)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	operationalMetrics, err := h.servs.ExecutionsService.GetOperationalMetrics(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}
	storageMetrics, err := h.servs.DestinationsService.GetStorageMetrics(ctx, operationalMetrics.AverageDailyGrowth)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	return echoutil.RenderNodx(c, http.StatusOK, indexPage(
		reqCtx, executionsQty, hourlyStats, pendingDatabases, recentExecutions, operationalMetrics, storageMetrics,
	))
}

func metricCard(label, value, description, accent string) nodx.Node {
	return component.CardBox(component.CardBoxParams{
		Class: "relative min-h-[108px] overflow-hidden py-4",
		Children: []nodx.Node{
			nodx.Div(nodx.Class("absolute -right-6 -top-6 size-20 rounded-full opacity-[.12] " + accent)),
			nodx.Div(
				nodx.Class("flex items-center justify-between"),
				nodx.P(nodx.Class("text-xs font-semibold uppercase tracking-[0.12em] text-base-content/45"), nodx.Text(label)),
				nodx.SpanEl(nodx.Class("size-2.5 rounded-full "+accent)),
			),
			nodx.P(nodx.Class("mt-3 text-[2rem] font-semibold leading-none tracking-[-0.045em]"), nodx.Text(value)),
			nodx.P(nodx.Class("mt-2 text-xs font-medium text-base-content/45"), nodx.Text(description)),
		},
	})
}

func operationalCard(title, value, description, link, linkText string) nodx.Node {
	return component.CardBox(component.CardBoxParams{
		Class: "h-full min-h-[190px]",
		Children: []nodx.Node{
			nodx.Div(
				nodx.Class("flex h-full flex-col justify-between gap-4"),
				nodx.Div(
					nodx.P(nodx.Class("text-xs font-semibold uppercase tracking-[0.12em] text-base-content/40"), nodx.Text(title)),
					nodx.P(nodx.Class("mt-4 text-4xl font-semibold tracking-[-0.04em]"), nodx.Text(value)),
					nodx.P(nodx.Class("mt-1 text-sm text-base-content/60"), nodx.Text(description)),
				),
				nodx.A(
					nodx.Href(pathutil.BuildPath(link)),
					nodx.Class("btn btn-sm btn-ghost w-fit px-0 text-primary hover:bg-transparent"),
					nodx.Text(linkText+" →"),
				),
			),
		},
	})
}

func recentExecutionsCard(executions []dbgen.ExecutionsServicePaginateExecutionsRow) nodx.Node {
	rows := []nodx.Node{}
	for _, execution := range executions {
		status := component.StatusBadge(execution.Status)
		if execution.Status == "running" {
			progressLabel := execution.ProgressPhase
			if execution.ProgressTotalBytes.Valid && execution.ProgressTotalBytes.Int64 > 0 {
				percentage := execution.ProgressBytes * 100 / execution.ProgressTotalBytes.Int64
				if percentage > 99 {
					percentage = 99
				}
				progressLabel = fmt.Sprintf("%s · ~%d%%", progressLabel, percentage)
			}
			status = nodx.Div(
				component.StatusBadge(execution.Status),
				nodx.P(nodx.Class("mt-1 text-xs text-info"), nodx.Text(progressLabel)),
			)
		}
		fileSize := "—"
		if execution.FileSize.Valid {
			fileSize = strutil.FormatFileSize(execution.FileSize.Int64)
		}
		rows = append(rows, nodx.Tr(
			nodx.Td(status),
			nodx.Td(nodx.Class("font-medium"), nodx.Text(component.DatabaseLabel(execution.DatabaseName))),
			nodx.Td(nodx.Text(execution.BackupName)),
			nodx.Td(nodx.Text(execution.StartedAt.Local().Format("15:04:05"))),
			nodx.Td(nodx.Class("text-right"), nodx.Text(fileSize)),
		))
	}
	if len(rows) == 0 {
		rows = append(rows, component.EmptyResultsTr(component.EmptyResultsParams{
			Title: "No backups today", Subtitle: "Today's executions will appear here",
		}))
	}

	return component.CardBox(component.CardBoxParams{
		Class: "",
		Children: []nodx.Node{
			nodx.Div(
				nodx.Class("mb-6 flex items-center justify-between gap-4"),
				nodx.Div(
					component.H2Text("Latest backups today"),
					nodx.P(nodx.Class("text-sm text-base-content/60"), nodx.Text("The five most recent executions")),
				),
				nodx.A(
					nodx.Href(pathutil.BuildPath("/dashboard/executions")),
					nodx.Class("btn btn-sm btn-ghost border border-base-300"),
					nodx.Text("View all"),
				),
			),
			nodx.Div(
				nodx.Class("overflow-x-auto"),
				nodx.Table(
					nodx.Class("table table-sm text-nowrap"),
					nodx.Thead(nodx.Tr(
						nodx.Th(nodx.Text("Status")), nodx.Th(nodx.Text("Database")),
						nodx.Th(nodx.Text("Backup")), nodx.Th(nodx.Text("Started")),
						nodx.Th(nodx.Class("text-right"), nodx.Text("Size")),
					)),
					nodx.Tbody(rows...),
				),
			),
		},
	})
}

func summaryCharts(hourlyStats []dbgen.ExecutionsServiceGetTodayHourlyStatsRow, executionsQty dbgen.ExecutionsServiceGetExecutionsQtyRow) nodx.Node {
	type activityData struct {
		Labels  []string `json:"labels"`
		Success []int32  `json:"success"`
		Failed  []int32  `json:"failed"`
		Running []int32  `json:"running"`
	}
	data := activityData{}
	for _, row := range hourlyStats {
		data.Labels = append(data.Labels, fmt.Sprintf("%02d:00", row.Hour))
		data.Success = append(data.Success, row.Success)
		data.Failed = append(data.Failed, row.Failed)
		data.Running = append(data.Running, row.Running)
	}
	activityJSON, _ := json.Marshal(data)
	chartCard := func(title, subtitle, chartType, chartData, colorClass string) nodx.Node {
		return component.CardBox(component.CardBoxParams{
			Class: "h-full " + colorClass,
			Children: []nodx.Node{
				component.H2Text(title),
				nodx.P(nodx.Class("mt-1 text-sm text-base-content/50"), nodx.Text(subtitle)),
				nodx.Div(nodx.Class("mt-3 h-[185px] rounded-2xl bg-base-200/50 p-3"), nodx.Canvas(
					nodx.Attr("data-summary-chart", chartType),
					nodx.Attr("data-chart-data", chartData),
				)),
			},
		})
	}
	return chartCard("Backup activity today", "Executions started each hour", "activity", string(activityJSON), "border-primary/20")
}

func indexPage(
	reqCtx reqctx.Ctx,
	executionsQty dbgen.ExecutionsServiceGetExecutionsQtyRow,
	hourlyStats []dbgen.ExecutionsServiceGetTodayHourlyStatsRow,
	pendingDatabases []dbgen.ExecutionsServiceListDatabasesPendingTodayRow,
	recentExecutions []dbgen.ExecutionsServicePaginateExecutionsRow,
	operationalMetrics executionservice.OperationalMetrics,
	storageMetrics []destinationservice.StorageMetric,
) nodx.Node {
	completed := int64(executionsQty.Success) + int64(executionsQty.Failed)
	successRate := int64(0)
	if completed > 0 {
		successRate = int64(executionsQty.Success) * 100 / completed
	}

	lastSuccess := "No successful backup yet"
	if executionsQty.LastSuccessUnix > 0 {
		lastSuccess = "Last success at " + time.Unix(executionsQty.LastSuccessUnix, 0).Local().Format("15:04:05")
	}

	pendingItems := []nodx.Node{}
	for _, database := range pendingDatabases {
		statusLabel := "pending"
		statusClass := "border-warning/30 bg-warning/10 hover:bg-warning/20"
		attrs := []nodx.Node{}
		if database.BackupStatus == "running" {
			statusLabel = "running"
			statusClass = "border-info/30 bg-info/10"
		} else if database.BackupID != uuid.Nil {
			attrs = append(attrs,
				htmx.HxPost(pathutil.BuildPath(fmt.Sprintf("/dashboard/backups/%s/run", database.BackupID))),
				htmx.HxConfirm(fmt.Sprintf("Run the backup task for %s now?", database.DatabaseName)),
				htmx.HxDisabledELT("this"),
				nodx.Attr("hx-on::after-request", "if(event.detail.successful){setTimeout(()=>window.location.reload(),500)}"),
			)
		} else {
			statusLabel = "no active task"
			statusClass = "border-base-300 bg-base-200 text-base-content/45"
		}
		pendingItems = append(pendingItems, nodx.Button(
			nodx.Type("button"),
			nodx.Class("flex h-auto w-full items-center justify-between rounded-2xl border px-4 py-3 text-left font-semibold transition-colors "+statusClass),
			nodx.Group(attrs...),
			nodx.Text(database.DatabaseName),
			nodx.SpanEl(nodx.Class("text-xs opacity-70"), nodx.Text(statusLabel)),
		))
	}
	if len(pendingItems) == 0 {
		pendingItems = append(pendingItems, nodx.Div(
			nodx.Class("alert alert-success"),
			nodx.Text("All configured databases have a successful backup today."),
		))
	}

	coverageCard := component.CardBox(component.CardBoxParams{
		Class: "",
		Children: []nodx.Node{
			component.H2Text("Today's coverage"),
			nodx.Div(
				nodx.Class("mt-5 space-y-5"),
				nodx.Div(
					nodx.P(nodx.Class("text-sm text-base-content/60"), nodx.Text("Databases backed up")),
					nodx.P(nodx.Class("text-3xl font-bold"), nodx.Text(fmt.Sprintf("%d", executionsQty.DatabasesCovered))),
				),
				nodx.Div(
					nodx.P(nodx.Class("text-sm text-base-content/60"), nodx.Text("Data generated")),
					nodx.P(nodx.Class("text-3xl font-bold"), nodx.Text(strutil.FormatFileSize(executionsQty.TotalFileSize))),
				),
				nodx.Div(
					nodx.Class("rounded-box bg-base-200 p-3 text-sm text-base-content/70"),
					nodx.Text(fmt.Sprintf("%d total execution(s) today", executionsQty.All)),
				),
			),
		},
	})

	pendingCard := component.CardBox(component.CardBoxParams{
		Class: "h-full border border-warning/25",
		Children: []nodx.Node{
			nodx.Div(
				nodx.Class("flex flex-wrap items-start justify-between gap-3"),
				nodx.Div(
					component.H2Text("Databases pending today"),
					nodx.P(nodx.Class("mt-1 text-sm text-base-content/60"), nodx.Text("Databases without a successful backup since midnight")),
				),
				nodx.SpanEl(nodx.Class("badge badge-warning border-0 px-3 py-3 font-bold"), nodx.Text(fmt.Sprintf("%d pending", len(pendingDatabases)))),
			),
			nodx.Div(nodx.Class("mt-4 grid grid-cols-1 gap-2 desk:grid-cols-3"), nodx.Group(pendingItems...)),
		},
	})

	content := []nodx.Node{
		nodx.Div(
			nodx.Class("grid grid-cols-1 gap-4 desk:grid-cols-4"),
			metricCard("Successful", fmt.Sprintf("%d", executionsQty.Success), lastSuccess, "bg-success"),
			metricCard("Failed", fmt.Sprintf("%d", executionsQty.Failed), "Executions requiring attention", "bg-error"),
			metricCard("Running", fmt.Sprintf("%d", executionsQty.Running), "Backups currently in progress", "bg-info"),
			metricCard("Success rate", fmt.Sprintf("%d%%", successRate), fmt.Sprintf("%d completed today", completed), "bg-primary"),
		),
		nodx.Div(
			nodx.Class("mt-4 grid grid-cols-1 items-stretch gap-4 desk:grid-cols-2"),
			summaryCharts(hourlyStats, executionsQty),
			pendingCard,
		),
		nodx.Div(
			nodx.Class("mt-4 grid grid-cols-1 items-start gap-4 desk:grid-cols-3"),
			operationalMetricsSection(operationalMetrics, storageMetrics),
			recentExecutionsCard(recentExecutions),
			coverageCard,
		),
	}

	return layout.Dashboard(reqCtx, layout.DashboardParams{Title: "Summary", Body: content})
}
