package logger

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

// QueryForLog 把 URL 编码的查询字符串解码为可读形式（如 q=%E5%8C%97 -> q=北），
// 解码失败时保留原始片段，避免影响正常日志输出。
func QueryForLog(rawQuery string) string {
	if rawQuery == "" {
		return ""
	}
	parts := strings.Split(rawQuery, "&")
	for i, part := range parts {
		k, v, hasValue := strings.Cut(part, "=")
		if dk, err := url.QueryUnescape(k); err == nil {
			k = dk
		}
		if hasValue {
			if dv, err := url.QueryUnescape(v); err == nil {
				v = dv
			}
			parts[i] = k + "=" + v
		} else {
			parts[i] = k
		}
	}
	return strings.Join(parts, "&")
}

// BodyForLog 把请求/响应体转换为适合日志输出的字符串。
// 只返回 JSON、文本、表单、XML 等可读内容；图片、二进制流、SSE 等返回 ok=false 由调用方省略，
// 超过 maxBytes 时截断并附上原始字节数。
func BodyForLog(contentType string, body []byte, maxBytes int) (text string, ok bool) {
	if len(body) == 0 {
		return "", false
	}
	if !utf8.Valid(body) {
		return "", false
	}

	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if ct == "" {
		ct = strings.ToLower(strings.Split(http.DetectContentType(body), ";")[0])
	}
	if !loggableContentType(ct) {
		return "", false
	}

	if maxBytes <= 0 {
		maxBytes = 4096
	}
	if len(body) <= maxBytes {
		return string(body), true
	}
	prefix := body[:maxBytes]
	for len(prefix) > 0 && !utf8.Valid(prefix) {
		prefix = prefix[:len(prefix)-1]
	}
	return fmt.Sprintf("%s...(truncated, total %d bytes)", string(prefix), len(body)), true
}

func loggableContentType(ct string) bool {
	switch ct {
	case "application/octet-stream", "text/event-stream":
		return false
	}
	if strings.HasPrefix(ct, "text/") {
		return true
	}
	if strings.HasSuffix(ct, "+json") || strings.HasSuffix(ct, "+xml") {
		return true
	}
	switch ct {
	case "application/json", "application/xml", "application/javascript", "application/x-javascript",
		"application/x-www-form-urlencoded", "application/yaml", "application/x-yaml":
		return true
	default:
		return false
	}
}
