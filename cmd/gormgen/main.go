package main

import (
	"log"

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
	if err := logger.Init(cfg.Log.Level); err != nil {
		log.Fatal(err)
	}
	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		log.Fatal(err)
	}

	g := gen.NewGenerator(gen.Config{
		OutPath:      "./internal/repository/query",
		ModelPkgPath: "./internal/repository/model",
	})
	g.UseDB(db)

	// 生成数据库中所有表；也可指定表：g.ApplyBasic(g.GenerateModel("app_test"))
	g.ApplyBasic(g.GenerateAllTable()...)

	g.Execute()
}
