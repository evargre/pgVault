package summary

import (
	"fmt"
	"time"

	destinationservice "pgvault/internal/service/destinations"
	executionservice "pgvault/internal/service/executions"
	"pgvault/internal/util/strutil"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
)

func formatDuration(seconds float64) string {
	if seconds <= 0 {
		return "—"
	}
	return (time.Duration(seconds) * time.Second).Round(time.Second).String()
}

func compactMetric(label, value, detail string) nodx.Node {
	return nodx.Div(nodx.Class("rounded-xl bg-base-200/60 p-3"),
		nodx.P(nodx.Class("text-[10px] font-semibold uppercase tracking-[0.08em] text-base-content/45"), nodx.Text(label)),
		nodx.P(nodx.Class("mt-2 text-lg font-semibold tracking-tight"), nodx.Text(value)),
		nodx.P(nodx.Class("mt-1 text-[10px] leading-tight text-base-content/50"), nodx.Text(detail)),
	)
}

func operationalMetricsSection(metrics executionservice.OperationalMetrics, storage []destinationservice.StorageMetric) nodx.Node {
	destinationRows := make([]nodx.Node, 0, len(storage))
	for _, destination := range storage {
		value := strutil.FormatFileSize(destination.UsedBytes) + " used"
		detail := "Provider quota unavailable"
		forecast := ""
		if destination.CapacityKnown {
			value = strutil.FormatFileSize(destination.FreeBytes) + " free"
			detail = fmt.Sprintf("%s total · %s used", strutil.FormatFileSize(destination.TotalBytes), strutil.FormatFileSize(destination.UsedBytes))
			if destination.EstimatedDaysRemaining >= 0 {
				forecast = fmt.Sprintf("Estimated capacity in %d days", destination.EstimatedDaysRemaining)
			}
		} else if destination.Type == "s3" {
			detail = fmt.Sprintf("%s used · %d objects", strutil.FormatFileSize(destination.UsedBytes), destination.ObjectCount)
		}
		if destination.Error != "" {
			value, detail = "Unavailable", destination.Error
		}
		destinationRows = append(destinationRows, nodx.Div(nodx.Class("flex flex-wrap items-center justify-between gap-2 border-b border-base-300/60 py-2 last:border-0"),
			nodx.Div(nodx.P(nodx.Class("font-semibold"), nodx.Text(destination.Name)), nodx.P(nodx.Class("text-xs text-base-content/50"), nodx.Text(detail))),
			nodx.Div(nodx.Class("text-right"), nodx.P(nodx.Class("font-semibold"), nodx.Text(value)), nodx.If(forecast != "", nodx.P(nodx.Class("text-xs text-base-content/50"), nodx.Text(forecast)))),
		))
	}
	if len(destinationRows) == 0 {
		destinationRows = append(destinationRows, nodx.P(nodx.Class("py-5 text-sm text-base-content/50"), nodx.Text("No destinations configured")))
	}

	return component.CardBox(component.CardBoxParams{Class: "", Children: []nodx.Node{
		nodx.Div(nodx.Class("flex flex-wrap items-start justify-between gap-3"), nodx.Div(component.H2Text("Performance & storage"), nodx.P(nodx.Class("mt-1 text-sm text-base-content/50"), nodx.Text("14-day performance and current destination capacity"))), nodx.SpanEl(nodx.Class("badge badge-ghost"), nodx.Text("Live"))),
		nodx.Div(nodx.Class("mt-4 grid grid-cols-3 gap-2"),
			compactMetric("Average duration", formatDuration(metrics.AverageDurationSeconds), "Successful backups"),
			compactMetric("Average speed", strutil.FormatFileSize(int64(metrics.AverageSpeedBytes))+"/s", "Effective throughput"),
			compactMetric("Daily growth", strutil.FormatFileSize(metrics.AverageDailyGrowth), "Average generated data"),
		),
		nodx.Div(nodx.Class("mt-4 rounded-xl border border-base-300/70 px-4"), nodx.Group(destinationRows...)),
	}})
}
