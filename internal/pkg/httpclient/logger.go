package httpclient

import (
	"net/url"
	"strings"
	"time"

	"github.com/imroc/req/v3"
	"github.com/sirupsen/logrus"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
)

// maxBodyLogBytes 限制单条 HTTP 客户端日志中请求体/响应体的最大字节数。
const maxBodyLogBytes = 4 * 1024

// sensitiveQueryKeys 是需要在日志 URL 中脱敏的查询参数。
var sensitiveQueryKeys = map[string]bool{
	"key":          true,
	"token":        true,
	"access_token": true,
	"api_key":      true,
	"apikey":       true,
	"secret":       true,
	"password":     true,
}

// logResponse 是挂载在 req.OnAfterResponse 上的统一出站日志回调。
// 该阶段 req 已缓冲好响应体，可直接读取请求和响应信息。
func logResponse(_ *req.Client, resp *req.Response) error {
	r := resp.Request
	// 网络层失败时 resp.Response 为 nil，StatusCode/Header 都嵌在 http.Response 上，需要先判空。
	status := 0
	contentType := ""
	if resp.Response != nil {
		status = resp.StatusCode
		contentType = resp.Header.Get("Content-Type")
	}
	fields := logrus.Fields{
		"method":     r.Method,
		"url":        maskedURL(r.URL),
		"status":     status,
		"latency_ms": float64(time.Since(r.StartTime).Microseconds()) / 1000,
	}
	if body, ok := logger.BodyForLog(r.Headers.Get("Content-Type"), r.Body, maxBodyLogBytes); ok {
		fields["req_body"] = body
	}
	if body, ok := logger.BodyForLog(contentType, resp.Bytes(), maxBodyLogBytes); ok {
		fields["resp_body"] = body
	}

	entry := logger.WithContext(r.Context()).WithFields(fields)
	if resp.Err != nil {
		entry.WithError(resp.Err).Error("httpclient")
	} else {
		entry.Info("httpclient")
	}
	// 返回 nil，避免覆盖或改变 req 原有的 resp.Err。
	return nil
}

func maskedURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	cp := *u
	q := cp.Query()
	for k := range q {
		if sensitiveQueryKeys[strings.ToLower(k)] {
			q.Set(k, "***")
		}
	}
	cp.RawQuery = logger.QueryForLog(q.Encode())
	return cp.String()
}
