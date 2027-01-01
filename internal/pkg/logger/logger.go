package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
	"github.com/soladxy/oyasumi/internal/config"
)

const logRetention = 7 * 24 * time.Hour

var defaultLogger *logrus.Logger

// Init 初始化一个独立的 logrus 实例。
// 终端输出带颜色；cfg.File 非空时同时按天写入本地文件，文件内容不带颜色控制符。
func Init(cfg config.LogConfig) error {
	log, err := New(cfg.Level, NewTextFormatter(TextFormatterOptions{
		Color:           true,
		TimestampFormat: "2006-01-02 15:04:05",
	}))
	if err != nil {
		return err
	}
	if cfg.File != "" {
		hook, err := newFileHook(cfg.File)
		if err != nil {
			return err
		}
		log.AddHook(hook)
	}
	defaultLogger = log
	return nil
}

// fileHook 把日志以无颜色格式同步写入本地文件，作为终端彩色输出的补充。
type fileHook struct {
	writer    io.Writer
	formatter logrus.Formatter
}

func newFileHook(file string) (*fileHook, error) {
	return newFileHookWithClock(file, rotatelogs.Local)
}

func newFileHookWithClock(file string, clock rotatelogs.Clock) (*fileHook, error) {
	ext := filepath.Ext(file)
	pattern := strings.TrimSuffix(file, ext) + "-%Y-%m-%d" + ext
	writer, err := rotatelogs.New(
		pattern,
		rotatelogs.WithClock(clock),
		rotatelogs.WithLinkName(file),
		rotatelogs.WithRotationTime(24*time.Hour),
		rotatelogs.WithMaxAge(logRetention),
	)
	if err != nil {
		return nil, fmt.Errorf("初始化日志轮转失败: %w", err)
	}
	return &fileHook{
		writer: writer,
		formatter: NewTextFormatter(TextFormatterOptions{
			Color:           false,
			TimestampFormat: "2006-01-02 15:04:05",
		}),
	}, nil
}

func (h *fileHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *fileHook) Fire(entry *logrus.Entry) error {
	line, err := h.formatter.Format(entry)
	if err != nil {
		return err
	}
	_, err = h.writer.Write(line)
	return err
}

func (h *fileHook) Close() error {
	if closer, ok := h.writer.(io.Closer); ok {
		return closer.Close()
	}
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
