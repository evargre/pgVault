package executions

import (
	execsvc "pgvault/internal/service/executions"
	"pgvault/internal/view/web/dashboard/filters"
	"github.com/google/uuid"
)

// historyFilterData holds the filters of the execution history page. The
// same values are used by the page form and by the list endpoint.
type historyFilterData struct {
	Database string `query:"database"`
	Backup   string `query:"backup"`
	Status   string `query:"status"`
	Scope    string `query:"scope"`
}

func (f historyFilterData) normalizedScope() string {
	if f.Scope == "all" {
		return "all"
	}
	return "today"
}

func (f historyFilterData) normalizedStatus() string {
	switch f.Status {
	case "success", "failed", "running":
		return f.Status
	default:
		return ""
	}
}

// params builds the paginated query for the list endpoint.
func (f historyFilterData) params(page, limit int) (execsvc.PaginateExecutionsParams, error) {
	databaseFilter, err := filters.ParseOptionalUUID(f.Database)
	if err != nil {
		return execsvc.PaginateExecutionsParams{}, err
	}
	backupFilter, err := filters.ParseOptionalUUID(f.Backup)
	if err != nil {
		return execsvc.PaginateExecutionsParams{}, err
	}
	return execsvc.PaginateExecutionsParamsFromFilters(
		execsvc.ExecutionPeriodFilter{Scope: f.normalizedScope()},
		page, limit,
		databaseFilter, uuid.NullUUID{}, backupFilter,
		f.normalizedStatus(), "",
	)
}

// queryParams returns the filters as URL parameters, used to build the
// list URL so that auto-refresh keeps the current filters.
func (f historyFilterData) queryParams() map[string]string {
	return map[string]string{
		"database": f.Database,
		"backup":   f.Backup,
		"status":   f.normalizedStatus(),
		"scope":    f.normalizedScope(),
	}
}
