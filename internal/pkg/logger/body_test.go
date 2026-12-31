package logger

import (
	"bytes"
	"strings"
	"testing"
)

func TestQueryForLog(t *testing.T) {
	got := QueryForLog("q=%E5%8C%97%E4%BA%AC&name=a+b&flag")
	if got != "q=北京&name=a b&flag" {
		t.Fatalf("unexpected query: %q", got)
	}
}

func TestBodyForLog(t *testing.T) {
	if _, ok := BodyForLog("application/json", nil, 1024); ok {
		t.Fatal("empty body should be omitted")
	}
	if _, ok := BodyForLog("image/png", []byte{0x89, 'P', 'N', 'G'}, 1024); ok {
		t.Fatal("image body should be omitted")
	}
	if _, ok := BodyForLog("application/octet-stream", []byte("plain bytes"), 1024); ok {
		t.Fatal("octet-stream body should be omitted")
	}
	if _, ok := BodyForLog("text/event-stream", []byte("data: {}\n\n"), 1024); ok {
		t.Fatal("SSE body should be omitted")
	}
	if _, ok := BodyForLog("", []byte{0xff, 0xfe, 0x00, 0x01}, 1024); ok {
		t.Fatal("non-utf8 body should be omitted")
	}

	got, ok := BodyForLog("application/json; charset=utf-8", []byte(`{"msg":"ok"}`), 1024)
	if !ok || got != `{"msg":"ok"}` {
		t.Fatalf("unexpected json body: %q ok=%v", got, ok)
	}

	got, ok = BodyForLog("", []byte("plain text"), 1024)
	if !ok || got != "plain text" {
		t.Fatalf("unexpected sniffed text: %q ok=%v", got, ok)
	}

	got, ok = BodyForLog("application/json", bytes.Repeat([]byte("a"), 100), 10)
	if !ok || !strings.HasSuffix(got, "(truncated, total 100 bytes)") || len(got) != 10+len("...(truncated, total 100 bytes)") {
		t.Fatalf("unexpected truncated body: %q", got)
	}
}
