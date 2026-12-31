package logger

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

func TestFormatValueKeepsReadableTextOnSingleLine(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{`{"st":0,"msg":"success","note":"hello world"}`, `{"st":0,"msg":"success","note":"hello world"}`},
		{"line1\nline2\r\nline3\tend", `line1\nline2\r\nline3\tend`},
		{"plain text", "plain text"},
		{errors.New("upstream timeout after 10s"), "upstream timeout after 10s"},
		{200, "200"},
	}
	for _, tc := range cases {
		if got := formatValue(tc.in); got != tc.want {
			t.Fatalf("formatValue(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTextFormatterColorsKeysNotValues(t *testing.T) {
	f := NewTextFormatter(TextFormatterOptions{Color: true})
	body, err := f.Format(&logrus.Entry{
		Time:    time.Date(2026, 12, 31, 12, 0, 0, 0, time.Local),
		Level:   logrus.InfoLevel,
		Message: "request",
		Data:    logrus.Fields{"resp_body": `{"st":0}`},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	if !strings.Contains(s, ansiBlue+"msg"+ansiReset+"=") || !strings.Contains(s, ansiBlue+"resp_body"+ansiReset+`={"st":0}`) {
		t.Fatalf("unexpected formatted output: %q", s)
	}
}
