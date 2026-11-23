package archives

import (
	execsvc "pgvault/internal/service/executions"
	"pgvault/internal/view/web/dashboard/filters"
	"github.com/google/uuid"
)

type archivesFilterData struct {
	Database string `query:"database"`
	Backup   string `query:"backup"`
	Scope    string `query:"scope"`
}

func (f archivesFilterData) normalizedScope() string {
	if f.Scope == "today" {
		return "today"
	}
	return "all"
}

func archivesExecutionsParams(
	filter archivesFilterData, page, limit int,
) (execsvc.PaginateExecutionsParams, error) {
	databaseFilter, err := filters.ParseOptionalUUID(filter.Database)
	if err != nil {
		return execsvc.PaginateExecutionsParams{}, err
	}
	backupFilter, err := filters.ParseOptionalUUID(filter.Backup)
	if err != nil {
		return execsvc.PaginateExecutionsParams{}, err
	}

	return execsvc.PaginateExecutionsParamsFromFilters(
		execsvc.ExecutionPeriodFilter{Scope: filter.normalizedScope()},
		page, limit,
		databaseFilter, uuid.NullUUID{}, backupFilter,
		"success", "",
	)
}

func archivesListQueryParams(filter archivesFilterData) map[string]string {
	return map[string]string{
		"database": filter.Database,
		"backup":   filter.Backup,
		"scope":    filter.normalizedScope(),
	}
}