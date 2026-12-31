package service

// JinrishiciSentence 今日诗词返回的诗词数据。
type JinrishiciSentence struct {
	ID                string           `json:"id"`                // 诗词 ID
	Content           string           `json:"content"`           // 推荐诗句
	Popularity        int64            `json:"popularity"`        // 热度
	Origin            JinrishiciOrigin `json:"origin"`            // 诗词出处
	MatchTags         []string         `json:"matchTags"`         // 匹配标签
	RecommendedReason string           `json:"recommendedReason"` // 推荐理由
	CacheAt           string           `json:"cacheAt"`           // 缓存时间
}

// JinrishiciOrigin 诗词出处信息。
type JinrishiciOrigin struct {
	Title     string   `json:"title"`     // 标题
	Dynasty   string   `json:"dynasty"`   // 朝代
	Author    string   `json:"author"`    // 作者
	Content   []string `json:"content"`   // 全文
	Translate []string `json:"translate"` // 译文
}

// jinrishiciAPIResponse 今日诗词接口响应。
type jinrishiciAPIResponse struct {
	Status     string              `json:"status"`     // 请求状态
	Data       *JinrishiciSentence `json:"data"`       // 诗词数据
	ErrCode    int                 `json:"errCode"`    // 错误码
	ErrMessage string              `json:"errMessage"` // 错误信息
}

// ShanbayQuote 扇贝每日一句数据。
type ShanbayQuote struct {
	ID            string   `json:"id"`              // 句子 ID
	Content       string   `json:"content"`         // 英文原句
	Author        string   `json:"author"`          // 作者
	AssignDate    string   `json:"assign_date"`     // 分配日期
	Translation   string   `json:"translation"`     // 中文翻译
	ShareURL      string   `json:"share_url"`       // 分享链接
	ShareImgURLs  []string `json:"share_img_urls"`  // 分享图片链接
	OriginImgURLs []string `json:"origin_img_urls"` // 原图链接
	PosterImgURLs []string `json:"poster_img_urls"` // 海报图片链接
}
