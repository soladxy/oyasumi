package database

import (
	"context"
	_ "embed"
	"fmt"

	"gorm.io/gorm"
)

//go:embed schema.sql
var schemaSQL string

// Migrate 在事务内执行内嵌的幂等 SQL，补齐缺失的表、索引和初始数据。
func Migrate(ctx context.Context, db *gorm.DB) error {
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Exec(schemaSQL).Error
	})
	if err != nil {
		return fmt.Errorf("执行内嵌 SQL 失败: %w", err)
	}
	return nil
}
