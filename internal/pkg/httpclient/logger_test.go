package httpclient

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestNewClientOnAfterResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := newClient()
	resp, err := c.R().Get(srv.URL + "?q=%E5%8C%97")
	if err != nil || resp.String() != `{"ok":true}` {
		t.Fatalf("unexpected response: %v %s", err, resp.String())
	}

	// 网络错误时 resp.Response 为 nil，回调应记录错误而不 panic，且原错误正常返回。
	if _, err := c.R().Get("http://127.0.0.1:1/unreachable"); err == nil {
		t.Fatal("expected connection error")
	}
}

func TestMaskedURL(t *testing.T) {
	u, err := url.Parse("https://restapi.amap.com/v3/place/text?key=secret-key&keywords=北京&token=abc")
	if err != nil {
		t.Fatal(err)
	}
	got := maskedURL(u)
	want := "https://restapi.amap.com/v3/place/text?key=***&keywords=北京&token=***"
	if got != want {
		t.Fatalf("unexpected masked url:\n got: %s\nwant: %s", got, want)
	}
	if maskedURL(nil) != "" {
		t.Fatal("nil url should return empty string")
	}
}
