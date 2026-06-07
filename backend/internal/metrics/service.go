package metrics

import (
	"context"
	"errors"
	"strings"
)

type Service struct {
	repo      *Repo
	collector Collector
}

func NewService(repo *Repo, collector Collector) *Service {
	return &Service{repo: repo, collector: collector}
}

func (s *Service) CollectAndStore(ctx context.Context, projectID, namespace, appName string) (Snapshot, error) {
	if s.collector == nil {
		return Snapshot{}, errors.New("metrics_collector_not_configured")
	}
	m, err := s.collector.Collect(ctx, strings.TrimSpace(namespace), strings.TrimSpace(appName))
	if err != nil {
		return Snapshot{}, err
	}
	m.ProjectID = projectID
	if err := s.repo.Insert(ctx, m); err != nil {
		return Snapshot{}, err
	}
	return m, nil
}

func (s *Service) LatestWithSamples(ctx context.Context, projectID string, sampleLimit int) (APIResponse, error) {
	samples, err := s.repo.ListRecentByProject(ctx, projectID, sampleLimit)
	if err != nil {
		return APIResponse{}, err
	}

	var latest *Snapshot
	if len(samples) > 0 {
		latest = &samples[0]
	} else {
		l, err := s.repo.LatestByProject(ctx, projectID)
		if err == nil {
			latest = &l
		}
	}

	if latest == nil {
		return APIResponse{WindowSamples: []Snapshot{}}, nil
	}

	updatedAt := latest.Timestamp
	return APIResponse{
		CPUUsage:      latest.CPUUsage,
		MemoryUsage:   latest.MemoryUsage,
		RequestRate:   latest.RequestRate,
		ErrorRate:     latest.ErrorRate,
		LatencyP95Ms:  latest.LatencyP95Ms,
		PodRestarts:   latest.PodRestarts,
		UpdatedAt:     &updatedAt,
		WindowSamples: samples,
	}, nil
}
