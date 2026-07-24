package destinations

import (
	"context"
	"fmt"
)

type StorageMetric struct {
	Name, Type, Error                             string
	UsedBytes, TotalBytes, FreeBytes, ObjectCount int64
	CapacityKnown                                 bool
	EstimatedDaysRemaining                        int64
}

func (s *Service) GetStorageMetrics(ctx context.Context, averageDailyGrowth int64) ([]StorageMetric, error) {
	destinations, err := s.GetAllDestinations(ctx)
	if err != nil {
		return nil, err
	}
	metrics := make([]StorageMetric, 0, len(destinations))
	for _, destination := range destinations {
		metric := StorageMetric{Name: destination.Name, Type: destination.Type, EstimatedDaysRemaining: -1}
		if destination.Type == "local" && destination.LocalPath.Valid {
			total, used, free, capacityErr := s.ints.StorageClient.LocalCapacity(destination.LocalPath.String)
			if capacityErr != nil {
				metric.Error = capacityErr.Error()
			} else {
				metric.TotalBytes, metric.UsedBytes, metric.FreeBytes, metric.CapacityKnown = total, used, free, true
				if averageDailyGrowth > 0 {
					metric.EstimatedDaysRemaining = free / averageDailyGrowth
				}
			}
		} else if destination.Type == "s3" {
			used, objects, usageErr := s.ints.StorageClient.S3Usage(ctx, destination.DecryptedAccessKey, destination.DecryptedSecretKey, destination.Region, destination.Endpoint, destination.BucketName)
			if usageErr != nil {
				metric.Error = usageErr.Error()
			} else {
				metric.UsedBytes, metric.ObjectCount = used, objects
			}
		} else {
			metric.Error = fmt.Sprintf("unsupported destination type %q", destination.Type)
		}
		metrics = append(metrics, metric)
	}
	return metrics, nil
}
