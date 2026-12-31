package httpclient

import (
	"time"

	"github.com/imroc/req/v3"
)

const (
	amapBaseURL      = "https://restapi.amap.com/v3"
	amapKey          = "7859049e8b68c87bcc1dddc7c0efc57c" // 高德 Web 服务 Key
	requestTimeout   = 10 * time.Second
	defaultUserAgent = "amap-nominatim-proxy/2.0 (oyasumi)"
	amapTileUA       = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
	amapTileReferer  = "https://www.amap.com/"
)

// newClient 创建带默认出站日志的 req 客户端，后续所有客户端实例都基于它配置。
func newClient() *req.Client {
	return req.C().OnAfterResponse(logResponse)
}

// NewAMap 创建预配置好高德地址、key、超时和 User-Agent 的 HTTP 客户端。
func NewAMap() *req.Client {
	return newClient().
		SetBaseURL(amapBaseURL).
		SetCommonQueryParam("key", amapKey).
		SetTimeout(requestTimeout).
		SetUserAgent(defaultUserAgent)
}

// NewAMapTile 创建用于拉取高德瓦片的路由。瓦片来自多个域名，由 service 拼接完整 URL。
func NewAMapTile() *req.Client {
	return newClient().
		SetTimeout(requestTimeout).
		SetUserAgent(amapTileUA).
		SetCommonHeader("Referer", amapTileReferer)
}

// NewSimple 创建通用 HTTP 客户端，适用于只有单个接口、由 service 自行拼接完整 URL 的第三方服务。
func NewSimple() *req.Client {
	return newClient().
		SetTimeout(requestTimeout).
		SetUserAgent(defaultUserAgent)
}
