package executions

import "context"

func (s *Service) FailInterruptedExecutions(ctx context.Context) (int64, error) {
	return s.dbgen.ExecutionsServiceFailInterruptedExecutions(ctx)
}
