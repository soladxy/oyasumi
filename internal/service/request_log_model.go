package service

import "time"

type RequestLogInput struct {
	Path string
	IP   string
}

type RequestLogQuery struct {
	Start string
	End   string
	Limit int
}

type VisitorLogQuery struct {
	Path  string
	Start string
	End   string
	Limit int
}

type URLStat struct {
	Path      string
	Requests  int64
	UniqueIPs int64
}

type VisitorStat struct {
	IP       string
	Requests int64
	LastSeen time.Time
}
