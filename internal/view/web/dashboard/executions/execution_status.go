package executions

import (
	"fmt"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/view/web/component"
	nodx "github.com/nodxdev/nodxgo"
)

func executionStatusWithProgress(
	execution dbgen.ExecutionsServicePaginateExecutionsRow,
) nodx.Node {
	if execution.Status != "running" {
		return component.StatusBadge(execution.Status)
	}

	progressLabel := execution.ProgressPhase
	if execution.ProgressTotalBytes.Valid && execution.ProgressTotalBytes.Int64 > 0 {
		percentage := execution.ProgressBytes * 100 / execution.ProgressTotalBytes.Int64
		if percentage > 99 {
			percentage = 99
		}
		progressLabel = fmt.Sprintf("%s · ~%d%%", progressLabel, percentage)
	}

	return nodx.Div(
		component.StatusBadge(execution.Status),
		nodx.P(nodx.Class("mt-1 text-xs text-info"), nodx.Text(progressLabel)),
	)
}

func integrityBadge(status string) nodx.Node {
	class := "badge-neutral"
	switch status {
	case "verified":
		class = "badge-success"
	case "corrupted":
		class = "badge-error"
	case "created":
		class = "badge-info"
	}

	return nodx.SpanEl(
		nodx.ClassMap{
			"badge": true,
			class:   true,
		},
		nodx.Text(status),
	)
}
