package logger

import (
	"context"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
)

var defaultLogger *logrus.Logger

// Init 初始化一个独立的 logrus 实例。
func Init(level string) error {
	log, err := New(level, NewTextFormatter(TextFormatterOptions{
		Color:           true,
		TimestampFormat: "2006-01-02 15:04:05",
	}))
	if err != nil {
		return err
	}
	defaultLogger = log
	return nil
}

// New 创建一个新的 logrus 实例，formatter 可在创建时自定义。
func New(level string, formatter logrus.Formatter) (*logrus.Logger, error) {
	log := logrus.New()
	log.SetOutput(os.Stdout)

	lvl, err := logrus.ParseLevel(level)
	if err != nil {
		return nil, fmt.Errorf("解析 LOG_LEVEL 失败: %w", err)
	}
	log.SetLevel(lvl)
	log.SetReportCaller(true)
	log.SetFormatter(formatter)
	return log, nil
}

// WithContext 返回带上下文的日志入口，request_id 由 Formatter 从 context 中读取。
// 未调用 Init 时（如独立单元测试）回退到 logrus 默认 logger，避免空指针。
func WithContext(ctx context.Context) *logrus.Entry {
	if defaultLogger == nil {
		return logrus.WithContext(ctx)
	}
	return defaultLogger.WithContext(ctx)
}
