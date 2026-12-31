package controller

// dailyPoemResponse 每日诗词响应数据。
type dailyPoemResponse struct {
	Content     string   `json:"content"`      // 推荐诗句
	Title       string   `json:"title"`        // 标题
	Dynasty     string   `json:"dynasty"`      // 朝代
	Author      string   `json:"author"`       // 作者
	FullContent []string `json:"full_content"` // 全文
	Translation []string `json:"translation"`  // 译文
	CacheAt     string   `json:"cache_at"`     // 缓存时间，time.DateTime 格式
}

// dailyQuoteResponse 每日一句响应数据。
type dailyQuoteResponse struct {
	Content      string   `json:"content"`        // 英文原句
	Author       string   `json:"author"`         // 作者
	AssignDate   string   `json:"assign_date"`    // 分配日期
	Translation  string   `json:"translation"`    // 中文翻译
	ShareImgURLs []string `json:"share_img_urls"` // 分享图片链接，仅保留一张
}
