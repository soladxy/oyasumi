package controller

// URLStatsRequest 按 URL 统计请求参数。
type URLStatsRequest struct {
	// Start 起始日期，格式为 YYYYMMDD（如 20270102）。
	Start string `query:"start" json:"start,omitempty" jsonschema:"起始日期，格式 YYYYMMDD，可不传"`
	// End 结束日期，格式为 YYYYMMDD（如 20270102）。
	End string `query:"end" json:"end,omitempty" jsonschema:"结束日期，格式 YYYYMMDD，可不传"`
	// Limit 返回条数，默认 50，最大 500。
	Limit string `query:"limit" json:"limit,omitempty" jsonschema:"返回条数，默认 50，最大 500"`
}

// VisitorStatsRequest 访问者统计请求参数。
type VisitorStatsRequest struct {
	// Path 只统计指定 URL 路径，为空统计全部。
	Path string `query:"path" json:"path,omitempty" jsonschema:"只统计指定 URL 路径，为空统计全部"`
	// Start 起始日期，格式为 YYYYMMDD（如 20270102）。
	Start string `query:"start" json:"start,omitempty" jsonschema:"起始日期，格式 YYYYMMDD，可不传"`
	// End 结束日期，格式为 YYYYMMDD（如 20270102）。
	End string `query:"end" json:"end,omitempty" jsonschema:"结束日期，格式 YYYYMMDD，可不传"`
	// Limit 返回条数，默认 50，最大 500。
	Limit string `query:"limit" json:"limit,omitempty" jsonschema:"返回条数，默认 50，最大 500"`
}

// URLStatItem 单个 URL 的请求统计。
type URLStatItem struct {
	Path      string `json:"path"`
	Requests  int64  `json:"requests"`
	UniqueIPs int64  `json:"unique_ips"`
}

// VisitorStatItem 单个访问者的请求统计。
type VisitorStatItem struct {
	IP       string `json:"ip"`
	Requests int64  `json:"requests"`
	LastSeen string `json:"last_seen"`
}
