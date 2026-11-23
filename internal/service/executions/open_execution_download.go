package executions

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"pgvault/internal/database/dbgen"
	"pgvault/internal/util/strutil"
	"github.com/google/uuid"
)

// ExecutionDownload is an open stream or local path for an execution backup archive.
type ExecutionDownload struct {
	FileName      string
	ContentType   string
	ContentLength int64
	LocalPath     string
	Body          io.ReadCloser
}

func (s *Service) getExecutionDownloadData(
	ctx context.Context, executionID uuid.UUID,
) (dbgen.ExecutionsServiceGetDownloadLinkOrPathDataRow, error) {
	return s.dbgen.ExecutionsServiceGetDownloadLinkOrPathData(
		ctx, dbgen.ExecutionsServiceGetDownloadLinkOrPathDataParams{
			ExecutionID:   executionID,
			DecryptionKey: s.env.PGVAULT_ENCRYPTION_KEY,
		},
	)
}

// OpenExecutionDownload opens the backup archive for the given execution.
// The caller must close Body when LocalPath is empty.
func (s *Service) OpenExecutionDownload(
	ctx context.Context, executionID uuid.UUID,
) (*ExecutionDownload, error) {
	data, err := s.getExecutionDownloadData(ctx, executionID)
	if err != nil {
		return nil, err
	}

	if !data.Path.Valid {
		return nil, fmt.Errorf("execution has no file associated")
	}

	fileName := filepath.Base(data.Path.String)
	isConfiguredLocal := data.DestinationType.Valid && data.DestinationType.String == "local"
	if data.IsLocal || isConfiguredLocal {
		basePath := "/backups"
		if isConfiguredLocal {
			basePath = data.DestinationLocalPath.String
		}
		path, pathErr := s.ints.StorageClient.LocalGetFullPathAt(basePath, data.Path.String)
		if pathErr != nil {
			return nil, pathErr
		}
		return &ExecutionDownload{
			FileName:    fileName,
			ContentType: strutil.GetContentTypeFromFileName(fileName),
			LocalPath:   path,
		}, nil
	}

	body, contentLength, err := s.ints.StorageClient.S3Open(
		data.DecryptedAccessKey, data.DecryptedSecretKey, data.Region.String,
		data.Endpoint.String, data.BucketName.String, data.Path.String,
	)
	if err != nil {
		return nil, err
	}

	return &ExecutionDownload{
		FileName:      fileName,
		ContentType:   strutil.GetContentTypeFromFileName(fileName),
		ContentLength: contentLength,
		Body:          body,
	}, nil
}