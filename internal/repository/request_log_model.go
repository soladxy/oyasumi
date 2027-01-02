package repository

import "time"

// RequestLogFilter 请求统计时间范围与条数限制。
// Start/End 格式为 YYYYMMDD，空字符串表示不限。
type RequestLogFilter struct {
	Start string
	End   string
	Limit int
}

// VisitorLogFilter 访问者统计过滤条件。
// Start/End 格式为 YYYYMMDD，空字符串表示不限。
type VisitorLogFilter struct {
	Path  string
	Start string
	End   string
	Limit int
}

// URLStat 按 path 聚合后的请求统计。
type URLStat struct {
	Path      string `gorm:"column:path"`
	Requests  int64  `gorm:"column:requests"`
	UniqueIPs int64  `gorm:"column:unique_ips"`
}

// VisitorStat 单个访问者的请求统计。
type VisitorStat struct {
	IP       string    `gorm:"column:ip"`
	Requests int64     `gorm:"column:requests"`
	LastSeen time.Time `gorm:"column:last_seen"`
}
