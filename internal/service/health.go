package service

import (
	"context"

	"github.com/soladxy/oyasumi/internal/repository"
	"github.com/soladxy/oyasumi/internal/repository/model"
)

type HealthService interface {
	Ping(ctx context.Context) (*model.AppTest, error)
}

type healthService struct {
	appTestRepo repository.AppTestRepository
}

func NewHealthService(appTestRepo repository.AppTestRepository) HealthService {
	return &healthService{appTestRepo: appTestRepo}
}

func (s *healthService) Ping(ctx context.Context) (*model.AppTest, error) {
	return s.appTestRepo.First(ctx)
}
