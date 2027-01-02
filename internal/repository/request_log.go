package repository

import (
	"context"
	"time"

	"github.com/soladxy/oyasumi/internal/pkg/date"
	"github.com/soladxy/oyasumi/internal/repository/model"
	"github.com/soladxy/oyasumi/internal/repository/query"
	"gorm.io/gorm/clause"
)

type RequestLogRepository interface {
	Record(ctx context.Context, path, ip string) error
	URLStats(ctx context.Context, filter RequestLogFilter) ([]URLStat, error)
	VisitorStats(ctx context.Context, filter VisitorLogFilter) ([]VisitorStat, error)
}

type requestLogRepository struct {
	q *query.Query
}

func NewRequestLogRepository(q *query.Query) RequestLogRepository {
	return &requestLogRepository{q: q}
}

// Record 按 (stat_date, path, ip) upsert 并累计当天请求次数。
// created_at/updated_at 由 GORM 自动维护，冲突更新时显式刷新 updated_at。
func (r *requestLogRepository) Record(ctx context.Context, path, ip string) error {
	now := time.Now()
	statDate := now.Format(date.Layout)
	stat := r.q.RequestStat
	return stat.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: string(stat.StatDate.ColumnName())},
				{Name: string(stat.Path.ColumnName())},
				{Name: string(stat.IP.ColumnName())},
			},
			DoUpdates: clause.Assignments(map[string]any{
				string(stat.Requests.ColumnName()):  stat.Requests.Add(1),
				string(stat.UpdatedAt.ColumnName()): now,
			}),
		}).
		Create(&model.RequestStat{
			StatDate: statDate,
			Path:     path,
			IP:       ip,
			Requests: 1,
		})
}

func (r *requestLogRepository) URLStats(ctx context.Context, filter RequestLogFilter) ([]URLStat, error) {
	stat := r.q.RequestStat
	do := stat.WithContext(ctx)
	if filter.Start != "" {
		do = do.Where(stat.StatDate.Gte(filter.Start))
	}
	if filter.End != "" {
		do = do.Where(stat.StatDate.Lte(filter.End))
	}
	var stats []URLStat
	err := do.Select(
		stat.Path,
		stat.Requests.Sum().As("requests"),
		stat.IP.Distinct().Count().As("unique_ips"),
	).
		Group(stat.Path).
		Order(stat.Requests.Sum().Desc(), stat.Path.Asc()).
		Limit(filter.Limit).
		Scan(&stats)
	return stats, err
}

func (r *requestLogRepository) VisitorStats(ctx context.Context, filter VisitorLogFilter) ([]VisitorStat, error) {
	stat := r.q.RequestStat
	do := stat.WithContext(ctx)
	if filter.Path != "" {
		do = do.Where(stat.Path.Eq(filter.Path))
	}
	if filter.Start != "" {
		do = do.Where(stat.StatDate.Gte(filter.Start))
	}
	if filter.End != "" {
		do = do.Where(stat.StatDate.Lte(filter.End))
	}
	var stats []VisitorStat
	err := do.Select(
		stat.IP,
		stat.Requests.Sum().As("requests"),
		stat.UpdatedAt.Max().As("last_seen"),
	).
		Group(stat.IP).
		Order(stat.Requests.Sum().Desc(), stat.IP.Asc()).
		Limit(filter.Limit).
		Scan(&stats)
	return stats, err
}
