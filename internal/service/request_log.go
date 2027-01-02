package service

import (
	"context"

	"github.com/soladxy/oyasumi/internal/repository"
)

type RequestLogService interface {
	Record(ctx context.Context, input RequestLogInput) error
	URLStats(ctx context.Context, query RequestLogQuery) ([]URLStat, error)
	VisitorStats(ctx context.Context, query VisitorLogQuery) ([]VisitorStat, error)
}

type requestLogService struct {
	repo repository.RequestLogRepository
}

func NewRequestLogService(repo repository.RequestLogRepository) RequestLogService {
	return &requestLogService{repo: repo}
}

func (s *requestLogService) Record(ctx context.Context, input RequestLogInput) error {
	return s.repo.Record(ctx, input.Path, input.IP)
}

func (s *requestLogService) URLStats(ctx context.Context, query RequestLogQuery) ([]URLStat, error) {
	rows, err := s.repo.URLStats(ctx, repository.RequestLogFilter{
		Start: query.Start,
		End:   query.End,
		Limit: query.Limit,
	})
	if err != nil {
		return nil, err
	}
	stats := make([]URLStat, 0, len(rows))
	for _, row := range rows {
		stats = append(stats, URLStat{
			Path:      row.Path,
			Requests:  row.Requests,
			UniqueIPs: row.UniqueIPs,
		})
	}
	return stats, nil
}

func (s *requestLogService) VisitorStats(ctx context.Context, query VisitorLogQuery) ([]VisitorStat, error) {
	rows, err := s.repo.VisitorStats(ctx, repository.VisitorLogFilter{
		Path:  query.Path,
		Start: query.Start,
		End:   query.End,
		Limit: query.Limit,
	})
	if err != nil {
		return nil, err
	}
	stats := make([]VisitorStat, 0, len(rows))
	for _, row := range rows {
		stats = append(stats, VisitorStat{
			IP:       row.IP,
			Requests: row.Requests,
			LastSeen: row.LastSeen,
		})
	}
	return stats, nil
}
