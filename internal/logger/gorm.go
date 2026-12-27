package logger

import (
	"context"
	"errors"
	"time"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const slowSQLThreshold = 200 * time.Millisecond

// GormLogger 把 GORM 日志适配到全局 logrus。
type GormLogger struct{}

func NewGormLogger() gormlogger.Interface {
	return &GormLogger{}
}

func (l *GormLogger) LogMode(gormlogger.LogLevel) gormlogger.Interface {
	return l
}

func (l *GormLogger) Info(ctx context.Context, msg string, args ...interface{}) {
	WithContext(ctx).Infof(msg, args...)
}

func (l *GormLogger) Warn(ctx context.Context, msg string, args ...interface{}) {
	WithContext(ctx).Warnf(msg, args...)
}

func (l *GormLogger) Error(ctx context.Context, msg string, args ...interface{}) {
	WithContext(ctx).Errorf(msg, args...)
}

func (l *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	fields := logrus.Fields{
		"latency_ms": float64(elapsed.Microseconds()) / 1000,
		"rows":       rows,
	}
	entry := WithContext(ctx).WithFields(fields)

	switch {
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound):
		entry.WithError(err).Error(sql)
	case elapsed > slowSQLThreshold:
		entry.Warn(sql)
	default:
		entry.Debug(sql)
	}
}
