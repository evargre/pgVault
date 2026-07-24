package restorations

import (
	"context"
	"database/sql"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/service/executions"
	"pgvault/internal/util/paginateutil"
	"github.com/google/uuid"
)

type PaginateRestorationsParams struct {
	Page            int
	Limit           int
	ExecutionFilter uuid.NullUUID
	DatabaseFilter  uuid.NullUUID
	BackupFilter    uuid.NullUUID
	PeriodStart     sql.NullTime
	PeriodEnd       sql.NullTime
	StatusFilter    string
}

func (s *Service) PaginateRestorations(
	ctx context.Context, params PaginateRestorationsParams,
) (paginateutil.PaginateResponse, []dbgen.RestorationsServicePaginateRestorationsRow, error) {
	page := max(params.Page, 1)
	limit := min(max(params.Limit, 1), 100)

	count, err := s.dbgen.RestorationsServicePaginateRestorationsCount(
		ctx, dbgen.RestorationsServicePaginateRestorationsCountParams{
			ExecutionID:  params.ExecutionFilter,
			DatabaseID:   params.DatabaseFilter,
			BackupID:     params.BackupFilter,
			PeriodStart:  params.PeriodStart,
			PeriodEnd:    params.PeriodEnd,
			StatusFilter: sql.NullString{String: params.StatusFilter, Valid: params.StatusFilter != ""},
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

	restorations, err := s.dbgen.RestorationsServicePaginateRestorations(
		ctx, dbgen.RestorationsServicePaginateRestorationsParams{
			ExecutionID:  params.ExecutionFilter,
			DatabaseID:   params.DatabaseFilter,
			BackupID:     params.BackupFilter,
			PeriodStart:  params.PeriodStart,
			PeriodEnd:    params.PeriodEnd,
			StatusFilter: sql.NullString{String: params.StatusFilter, Valid: params.StatusFilter != ""},
			Limit:        int32(limit),
			Offset:       int32(offset),
		},
	)
	if err != nil {
		return paginateutil.PaginateResponse{}, nil, err
	}

	return paginateResponse, restorations, nil
}

func PaginateRestorationsParamsFromFilters(
	period executions.ExecutionPeriodFilter,
	page, limit int,
	executionFilter, databaseFilter, backupFilter uuid.NullUUID,
	statusFilter string,
) (PaginateRestorationsParams, error) {
	periodStart, periodEnd, err := executions.ResolveExecutionPeriod(period)
	if err != nil {
		return PaginateRestorationsParams{}, err
	}

	return PaginateRestorationsParams{
		Page:            page,
		Limit:           limit,
		ExecutionFilter: executionFilter,
		DatabaseFilter:  databaseFilter,
		BackupFilter:    backupFilter,
		PeriodStart:     periodStart,
		PeriodEnd:       periodEnd,
		StatusFilter:    statusFilter,
	}, nil
}
