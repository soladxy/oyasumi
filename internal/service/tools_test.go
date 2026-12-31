package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/imroc/req/v3"
)

func TestToolsService(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sentence", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User-Token") != jinrishiciToken {
			http.Error(w, "missing token", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"id":"1","content":"海上生明月，天涯共此时。","popularity":100,"origin":{"title":"望月怀远","dynasty":"唐代","author":"张九龄","content":["海上生明月，天涯共此时。"],"translate":null},"matchTags":["秋"],"recommendedReason":"","cacheAt":"2026-01-01T00:00:00"},"token":"t","ipAddress":"127.0.0.1"}`))
	})
	mux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":"bagqun","content":"In every walk with nature, one receives far more than he seeks.","author":"John Muir","assign_date":"2026-12-31","translation":"每一次与自然同行，都会有收获。","share_url":"https://web.shanbay.com/op/quotes/2026-12-31/"}`))
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	svc := &toolsService{
		client:        req.C(),
		jinrishiciURL: ts.URL + "/sentence",
		shanbayURL:    ts.URL + "/quote",
	}
	ctx := context.Background()

	sentence, err := svc.JinrishiciSentence(ctx)
	if err != nil {
		t.Fatalf("JinrishiciSentence() error: %v", err)
	}
	if sentence == nil || sentence.Content != "海上生明月，天涯共此时。" || sentence.Origin.Author != "张九龄" {
		t.Fatalf("unexpected jinrishici sentence: %+v", sentence)
	}

	quote, err := svc.ShanbayQuote(ctx)
	if err != nil {
		t.Fatalf("ShanbayQuote() error: %v", err)
	}
	if quote == nil || quote.Author != "John Muir" || quote.Translation == "" {
		t.Fatalf("unexpected shanbay quote: %+v", quote)
	}
}

func TestToolsServiceErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sentence", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"error","errCode":2002,"errMessage":"Token not issued"}`))
	})
	mux.HandleFunc("/quote", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	})
	ts := httptest.NewServer(mux)
	defer ts.Close()

	svc := &toolsService{
		client:        req.C(),
		jinrishiciURL: ts.URL + "/sentence",
		shanbayURL:    ts.URL + "/quote",
	}
	ctx := context.Background()

	if _, err := svc.JinrishiciSentence(ctx); err == nil {
		t.Fatal("expected jinrishici error")
	}
	if _, err := svc.ShanbayQuote(ctx); err == nil {
		t.Fatal("expected shanbay error")
	}
}
