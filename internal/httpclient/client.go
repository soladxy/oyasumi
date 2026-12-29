package httpclient

import (
	"time"

	"github.com/imroc/req/v3"
)

const (
	amapBaseURL      = "https://restapi.amap.com/v3"
	amapKey          = "" // TODO: 填入高德 Web 服务 Key
	requestTimeout   = 10 * time.Second
	defaultUserAgent = "amap-nominatim-proxy/2.0 (oyasumi)"
)

// NewAMap 创建预配置好高德地址、key、超时和 User-Agent 的 HTTP 客户端。
func NewAMap() *req.Client {
	return req.C().
		SetBaseURL(amapBaseURL).
		SetCommonQueryParam("key", amapKey).
		SetTimeout(requestTimeout).
		SetUserAgent(defaultUserAgent)
}
