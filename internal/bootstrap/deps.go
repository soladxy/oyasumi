package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/pkg/database"
	"github.com/soladxy/oyasumi/internal/pkg/httpclient"
	"github.com/soladxy/oyasumi/internal/pkg/middleware"
	"github.com/soladxy/oyasumi/internal/repository"
	"github.com/soladxy/oyasumi/internal/service"
)

// Build 手动装配数据库、HTTP 客户端、repository、service、controller 和 App。
func Build(cfg *config.Config) (*App, error) {
	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		return nil, err
	}
	schemaCtx, cancelSchema := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelSchema()
	if err := database.Migrate(schemaCtx, db); err != nil {
		return nil, fmt.Errorf("初始化数据库表结构失败: %w", err)
	}
	q := repository.NewQuery(db)

	appTestRepo := repository.NewAppTestRepository(q)
	healthSvc := service.NewHealthService(appTestRepo)

	requestLogRepo := repository.NewRequestLogRepository(q)
	requestLogSvc := service.NewRequestLogService(requestLogRepo)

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

	app := New(cfg)
	app.Use(
		requestid.New(),
		middleware.RequestRecorder(requestLogSvc),
		middleware.Logger(),
		middleware.Recover(),
	)

	app.Register(
		controller.NewHealthController(healthSvc),
		controller.NewNominatimController(nominatimSvc, nominatimRateLimit),
		controller.NewAMapTileController(tileSvc),
		controller.NewDailyController(toolsSvc),
		controller.NewStatsController(requestLogSvc),
	)
	return app, nil
}
