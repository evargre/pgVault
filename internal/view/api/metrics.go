package api

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (h *handlers) metricsHandler(c echo.Context) error {
	ctx := c.Request().Context()

	executionsQty, err := h.servs.ExecutionsService.GetExecutionsQty(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	restorationsQty, err := h.servs.RestorationsService.GetRestorationsQty(ctx)
	if err != nil {
		return c.String(http.StatusInternalServerError, err.Error())
	}

	body := fmt.Sprintf(`# HELP pgvault_executions_today_total Executions started today.
# TYPE pgvault_executions_today_total gauge
pgvault_executions_today_total %d
# HELP pgvault_executions_today_by_status Executions started today grouped by status.
# TYPE pgvault_executions_today_by_status gauge
pgvault_executions_today_by_status{status="running"} %d
pgvault_executions_today_by_status{status="success"} %d
pgvault_executions_today_by_status{status="failed"} %d
# HELP pgvault_executions_databases_covered_today Distinct databases with executions today.
# TYPE pgvault_executions_databases_covered_today gauge
pgvault_executions_databases_covered_today %d
# HELP pgvault_executions_total_file_size_today_bytes Total successful backup file size today in bytes.
# TYPE pgvault_executions_total_file_size_today_bytes gauge
pgvault_executions_total_file_size_today_bytes %d
# HELP pgvault_restorations_total Total restorations recorded.
# TYPE pgvault_restorations_total gauge
pgvault_restorations_total %d
# HELP pgvault_restorations_by_status Restorations grouped by status.
# TYPE pgvault_restorations_by_status gauge
pgvault_restorations_by_status{status="running"} %d
pgvault_restorations_by_status{status="success"} %d
pgvault_restorations_by_status{status="failed"} %d
`,
		executionsQty.All,
		executionsQty.Running,
		executionsQty.Success,
		executionsQty.Failed,
		executionsQty.DatabasesCovered,
		executionsQty.TotalFileSize,
		restorationsQty.All,
		restorationsQty.Running,
		restorationsQty.Success,
		restorationsQty.Failed,
	)

	return c.Blob(http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", []byte(body))
}
