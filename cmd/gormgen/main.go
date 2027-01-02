package main

import (
	"context"
	"log"
	"time"

	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/pkg/database"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"gorm.io/gen"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if err := logger.Init(cfg.Log); err != nil {
		log.Fatal(err)
	}
	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}
	schemaCtx, cancelSchema := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelSchema()
	if err := database.Migrate(schemaCtx, db); err != nil {
		log.Fatal(err)
	}

	genCfg := gen.Config{
		OutPath:           "./internal/repository/query",
		ModelPkgPath:      "./internal/repository/model",
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	}
	g := gen.NewGenerator(genCfg)
	g.UseDB(db)

	// 生成数据库中所有表；也可指定表：g.ApplyBasic(g.GenerateModel("app_test"))
	g.ApplyBasic(g.GenerateAllTable()...)

	g.Execute()
}
