package controller

import (
	"testing"

	"github.com/soladxy/oyasumi/internal/service"
)

func TestToDailyPoemResponse(t *testing.T) {
	resp, err := toDailyPoemResponse(&service.JinrishiciSentence{
		Content: "大漠孤烟直，长河落日圆。",
		Origin: service.JinrishiciOrigin{
			Title:     "使至塞上",
			Dynasty:   "唐代",
			Author:    "王维",
			Content:   []string{"单车欲问边，属国过居延。", "大漠孤烟直，长河落日圆。"},
			Translate: []string{"轻车要前往边关，路经的属国已过居延。"},
		},
		CacheAt: "2026-12-31T17:10:09.089958461",
	})
	if err != nil {
		t.Fatalf("toDailyPoemResponse() error: %v", err)
	}
	if resp.Content != "大漠孤烟直，长河落日圆。" || resp.Title != "使至塞上" ||
		resp.Dynasty != "唐代" || resp.Author != "王维" || len(resp.FullContent) != 2 ||
		len(resp.Translation) != 1 {
		t.Fatalf("unexpected poem response: %+v", resp)
	}
	if resp.CacheAt != "2026-12-31 17:10:09" {
		t.Fatalf("CacheAt = %q, want %q", resp.CacheAt, "2026-12-31 17:10:09")
	}
}

func TestToDailyQuoteResponse(t *testing.T) {
	resp := toDailyQuoteResponse(&service.ShanbayQuote{
		Content:       "In every walk with nature, one receives far more than he seeks.",
		Author:        "John Muir",
		AssignDate:    "2026-12-31",
		Translation:   "每一次与自然同行，都会有意外的收获。",
		ShareImgURLs:  []string{"https://img/1.jpg", "https://img/2.jpg"},
		ShareURL:      "https://web.shanbay.com/op/quotes/2026-12-31/",
		OriginImgURLs: []string{"https://img/origin.jpg"},
	})
	if resp.Content == "" || resp.Author != "John Muir" || resp.AssignDate != "2026-12-31" ||
		resp.Translation == "" {
		t.Fatalf("unexpected quote response: %+v", resp)
	}
	if len(resp.ShareImgURLs) != 1 || resp.ShareImgURLs[0] != "https://img/1.jpg" {
		t.Fatalf("unexpected ShareImgURLs: %+v", resp.ShareImgURLs)
	}
}
