package executions

import (
	"context"
	"database/sql"
	"time"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/paginateutil"
	"github.com/google/uuid"
)

type PaginateExecutionsParams struct {
	Page              int
	Limit             int
	DatabaseFilter    uuid.NullUUID
	DestinationFilter uuid.NullUUID
	BackupFilter      uuid.NullUUID
	PeriodStart       sql.NullTime
	PeriodEnd         sql.NullTime
	StatusFilter      string
	Tag               string
}

func (s *Service) PaginateExecutions(
	ctx context.Context, params PaginateExecutionsParams,
) (paginateutil.PaginateResponse, []dbgen.ExecutionsServicePaginateExecutionsRow, error) {
	page := max(params.Page, 1)
	limit := min(max(params.Limit, 1), 100)

	count, err := s.dbgen.ExecutionsServicePaginateExecutionsCount(
		ctx, dbgen.ExecutionsServicePaginateExecutionsCountParams{
			BackupID:      params.BackupFilter,
			DatabaseID:    params.DatabaseFilter,
			DestinationID: params.DestinationFilter,
			PeriodStart:   params.PeriodStart,
			PeriodEnd:     params.PeriodEnd,
			StatusFilter:  sql.NullString{String: params.StatusFilter, Valid: params.StatusFilter != ""},
			Tag:           sql.NullString{String: params.Tag, Valid: params.Tag != ""},
		},
	)
	if err != nil {
		return paginateutil.PaginateResponse{}, nil, err
	}

	paginateParams := paginateutil.PaginateParams{
		Page:  page,
		Limit: limit,
	}
	offset := paginateutil.CreateOffsetFromParams(paginateParams)
	paginateResponse := paginateutil.CreatePaginateResponse(paginateParams, int(count))

	executions, err := s.dbgen.ExecutionsServicePaginateExecutions(
		ctx, dbgen.ExecutionsServicePaginateExecutionsParams{
			BackupID:      params.BackupFilter,
			DatabaseID:    params.DatabaseFilter,
			DestinationID: params.DestinationFilter,
			PeriodStart:   params.PeriodStart,
			PeriodEnd:     params.PeriodEnd,
			StatusFilter:  sql.NullString{String: params.StatusFilter, Valid: params.StatusFilter != ""},
			Tag:           sql.NullString{String: params.Tag, Valid: params.Tag != ""},
			Limit:         int32(limit),
			Offset:        int32(offset),
		},
	)
	if err != nil {
		return paginateutil.PaginateResponse{}, nil, err
	}

	return paginateResponse, executions, nil
}

type ExecutionPeriodFilter struct {
	Scope    string
	DateFrom string
	DateTo   string
}

func ResolveExecutionPeriod(filter ExecutionPeriodFilter) (sql.NullTime, sql.NullTime, error) {
	if filter.Scope == "all" {
		return sql.NullTime{}, sql.NullTime{}, nil
	}

	if filter.DateFrom != "" || filter.DateTo != "" {
		start, err := ParseDateFilter(filter.DateFrom, false)
		if err != nil {
			return sql.NullTime{}, sql.NullTime{}, err
		}
		end, err := ParseDateFilter(filter.DateTo, true)
		if err != nil {
			return sql.NullTime{}, sql.NullTime{}, err
		}
		return start, end, nil
	}

	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return sql.NullTime{Time: todayStart, Valid: true}, sql.NullTime{Time: todayStart.AddDate(0, 0, 1), Valid: true}, nil
}

func ParseDateFilter(value string, endOfDay bool) (sql.NullTime, error) {
	if value == "" {
		return sql.NullTime{}, nil
	}

	parsed, err := time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return sql.NullTime{}, err
	}

	if endOfDay {
		parsed = parsed.AddDate(0, 0, 1)
	}

	return sql.NullTime{Time: parsed, Valid: true}, nil
}

func PaginateExecutionsParamsFromFilters(
	filter ExecutionPeriodFilter,
	page, limit int,
	databaseFilter, destinationFilter, backupFilter uuid.NullUUID,
	statusFilter, tag string,
) (PaginateExecutionsParams, error) {
	periodStart, periodEnd, err := ResolveExecutionPeriod(filter)
	if err != nil {
		return PaginateExecutionsParams{}, err
	}

	return PaginateExecutionsParams{
		Page:              page,
		Limit:             limit,
		DatabaseFilter:    databaseFilter,
		DestinationFilter: destinationFilter,
		BackupFilter:      backupFilter,
		PeriodStart:       periodStart,
		PeriodEnd:         periodEnd,
		StatusFilter:      statusFilter,
		Tag:               tag,
	}, nil
}
