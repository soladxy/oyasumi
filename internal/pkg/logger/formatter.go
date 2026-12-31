package logger

import (
	"bytes"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/sirupsen/logrus"
)

const (
	ansiReset  = "\x1b[0m"
	ansiGray   = "\x1b[90m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiRed    = "\x1b[31m"
	ansiCyan   = "\x1b[36m"
	ansiBlue   = "\x1b[34m"
)

type TextFormatterOptions struct {
	Color           bool
	TimestampFormat string
}

// TextFormatter 自定义文本格式，支持彩色输出，request_id 在打印时从 Entry.Context 读取。
type TextFormatter struct {
	color           bool
	timestampFormat string
}

func NewTextFormatter(opts TextFormatterOptions) *TextFormatter {
	if opts.TimestampFormat == "" {
		opts.TimestampFormat = time.DateTime
	}
	return &TextFormatter{color: opts.Color, timestampFormat: opts.TimestampFormat}
}

// Format 输出格式：时间 代码行 request_id msg=xxx key=value ...
func (f *TextFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	var b bytes.Buffer

	b.WriteString(f.colorize(entry.Time.Format(f.timestampFormat), ansiGray))
	b.WriteByte(' ')
	level := fmt.Sprintf("%-5s", strings.ToUpper(entry.Level.String()))
	b.WriteString(f.colorize(level, levelColor(entry.Level)))
	b.WriteByte(' ')
	b.WriteString(f.colorize(caller(entry), ansiGray))
	b.WriteByte(' ')
	b.WriteString(f.colorize(requestID(entry), ansiCyan))

	// key 用蓝色（含 msg= 的 key）做视觉分隔，value 保持默认色并原样展示，仅把换行转义保证单行。
	b.WriteByte(' ')
	b.WriteString(f.colorize("msg", ansiBlue))
	b.WriteByte('=')
	b.WriteString(formatValue(entry.Message))

	keys := make([]string, 0, len(entry.Data))
	for k := range entry.Data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteByte(' ')
		b.WriteString(f.colorize(k, ansiBlue))
		b.WriteByte('=')
		b.WriteString(formatValue(entry.Data[k]))
	}
	b.WriteByte('\n')
	return b.Bytes(), nil
}

func (f *TextFormatter) colorize(s, color string) string {
	if !f.color || color == "" {
		return s
	}
	return color + s + ansiReset
}

func requestID(entry *logrus.Entry) string {
	if entry.Context != nil {
		if rid := requestid.FromContext(entry.Context); rid != "" {
			return rid
		}
	}
	return "-"
}

func caller(entry *logrus.Entry) string {
	if entry.Caller == nil {
		return "-"
	}
	file := filepath.ToSlash(entry.Caller.File)
	if i := strings.LastIndex(file, "oyasumi/"); i >= 0 {
		file = file[i+len("oyasumi/"):]
	}
	return fmt.Sprintf("%s:%d", file, entry.Caller.Line)
}

func levelColor(level logrus.Level) string {
	switch level {
	case logrus.DebugLevel, logrus.TraceLevel:
		return ansiGray
	case logrus.InfoLevel:
		return ansiGreen
	case logrus.WarnLevel:
		return ansiYellow
	case logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		return ansiRed
	default:
		return ""
	}
}

// lineEscaper 只转义会破坏单行/对齐的控制字符，不再对 JSON、引号做外层包装转义，方便直接阅读。
var lineEscaper = strings.NewReplacer("\n", `\n`, "\r", `\r`, "\t", `\t`)

func formatValue(v any) string {
	switch val := v.(type) {
	case string:
		return lineEscaper.Replace(val)
	case error:
		return lineEscaper.Replace(val.Error())
	default:
		return lineEscaper.Replace(fmt.Sprint(v))
	}
}
