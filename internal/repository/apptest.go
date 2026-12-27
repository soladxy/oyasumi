package repository

import (
	"context"

	"github.com/soladxy/oyasumi/internal/repository/model"
	"github.com/soladxy/oyasumi/internal/repository/query"
)

type AppTestRepository interface {
	First(ctx context.Context) (*model.AppTest, error)
}

type appTestRepository struct {
	q *query.Query
}

func NewAppTestRepository(q *query.Query) AppTestRepository {
	return &appTestRepository{q: q}
}

func (r *appTestRepository) First(ctx context.Context) (*model.AppTest, error) {
	return r.q.AppTest.WithContext(ctx).First()
}
