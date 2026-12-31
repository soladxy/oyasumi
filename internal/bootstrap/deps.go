package bootstrap

import (
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/database"
	"github.com/soladxy/oyasumi/internal/httpclient"
	"github.com/soladxy/oyasumi/internal/middleware"
	"github.com/soladxy/oyasumi/internal/repository"
	"github.com/soladxy/oyasumi/internal/service"
)

// Build 手动装配数据库、HTTP 客户端、repository、service、controller 和 App。
func Build(cfg *config.Config) (*App, error) {
	q, err := database.NewQuery(cfg.Database)
	if err != nil {
		return nil, err
	}

	appTestRepo := repository.NewAppTestRepository(q)
	healthSvc := service.NewHealthService(appTestRepo)

	amapClient := httpclient.NewAMap()
	nominatimSvc := service.NewNominatimService(amapClient)
	nominatimRateLimit := middleware.RateLimit(middleware.RateLimitConfig{
		Rate:  cfg.RateLimit.NominatimRPS,
		Burst: cfg.RateLimit.NominatimBurst,
	})

	tileClient := httpclient.NewAMapTile()
	tileSvc := service.NewAMapTileService(tileClient)

	toolsClient := httpclient.NewSimple()
	toolsSvc := service.NewToolsService(toolsClient)

	app := New(cfg.HTTP)
	app.Register(
		controller.NewHealthController(healthSvc),
		controller.NewNominatimController(nominatimSvc, nominatimRateLimit),
		controller.NewAMapTileController(tileSvc),
		controller.NewDailyController(toolsSvc),
	)
	return app, nil
}
