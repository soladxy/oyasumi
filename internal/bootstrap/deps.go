package bootstrap

import (
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/database"
	"github.com/soladxy/oyasumi/internal/repository"
	"github.com/soladxy/oyasumi/internal/service"
)

// Build 手动装配数据库、repository、service、controller 和 App。
func Build(cfg *config.Config) (*App, error) {
	q, err := database.NewQuery(cfg.Database)
	if err != nil {
		return nil, err
	}

	appTestRepo := repository.NewAppTestRepository(q)
	healthSvc := service.NewHealthService(appTestRepo)

	app := New(cfg.HTTP)
	app.Register(controller.NewHealthController(healthSvc))
	return app, nil
}
