package repository

import (
	"github.com/soladxy/oyasumi/internal/repository/query"
	"gorm.io/gorm"
)

// NewQuery 返回 gorm gen 的 Query 对象。
func NewQuery(db *gorm.DB) *query.Query {
	return query.Use(db)
}
