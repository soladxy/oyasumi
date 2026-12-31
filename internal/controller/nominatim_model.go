package controller

// NominatimStatusRequest 状态接口请求参数。
type NominatimStatusRequest struct {
	// Format 返回格式，json 时输出官方 JSON。
	Format string `query:"format"`
}

// NominatimSearchRequest 搜索接口请求参数。
type NominatimSearchRequest struct {
	// Q 查询关键词。
	Q string `query:"q"`
	// Query 查询关键词别名。
	Query string `query:"query"`
	// Street 街道。
	Street string `query:"street"`
	// City 城市。
	City string `query:"city"`
	// State 省份或州。
	State string `query:"state"`
	// Country 国家。
	Country string `query:"country"`
	// Limit 返回数量上限。
	Limit string `query:"limit"`
	// LimitAlt 返回数量上限别名。
	LimitAlt string `query:"limit_"`
	// Bounded 是否限制在 viewbox 范围内。
	Bounded string `query:"bounded"`
	// Viewbox 视野范围，格式为 left,top,right,bottom。
	Viewbox string `query:"viewbox"`
}

// NominatimReverseRequest 逆地理编码请求参数。
type NominatimReverseRequest struct {
	// Lat 纬度。
	Lat string `query:"lat"`
	// Lon 经度。
	Lon string `query:"lon"`
}

type nominatimErrorResponse struct {
	Error string `json:"error"`
}
