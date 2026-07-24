package backups

import (
	"context"
)

func (s *Service) ListDistinctTags(ctx context.Context) ([]string, error) {
	return s.dbgen.BackupsServiceListDistinctTags(ctx)
}
