package logger

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

type fakeClock struct {
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	return c.now
}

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

func TestFileLogHasNoColorAndAppends(t *testing.T) {
	base := filepath.Join(t.TempDir(), "logs", "app.log")
	clock := &fakeClock{now: time.Date(2026, 1, 1, 12, 0, 0, 0, time.Local)}
	log, err := New("info", NewTextFormatter(TextFormatterOptions{Color: true}))
	if err != nil {
		t.Fatal(err)
	}
	hook, err := newFileHookWithClock(base, clock)
	if err != nil {
		t.Fatal(err)
	}
	defer hook.Close()
	log.AddHook(hook)

	log.WithField("resp_body", `{"st":0}`).Info("request")
	log.Warn("second")

	data, err := os.ReadFile(base)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if strings.Contains(s, "\x1b[") {
		t.Fatalf("file log should not contain ANSI color codes: %q", s)
	}
	if !strings.Contains(s, `msg=request resp_body={"st":0}`) || !strings.Contains(s, "msg=second") {
		t.Fatalf("unexpected file log content: %q", s)
	}
	if _, err := os.Stat(datedPath(base, "2026-01-01")); err != nil {
		t.Fatalf("expected dated log file: %v", err)
	}
}

func TestFileLogRotatesByDay(t *testing.T) {
	base := filepath.Join(t.TempDir(), "logs", "oyasumi.log")
	clock := &fakeClock{now: time.Date(2026, 1, 1, 23, 59, 0, 0, time.Local)}
	log, err := New("info", NewTextFormatter(TextFormatterOptions{Color: true}))
	if err != nil {
		t.Fatal(err)
	}
	hook, err := newFileHookWithClock(base, clock)
	if err != nil {
		t.Fatal(err)
	}
	defer hook.Close()
	log.AddHook(hook)

	log.Info("day1")
	clock.now = time.Date(2026, 1, 2, 0, 1, 0, 0, time.Local)
	log.Info("day2")

	for date, want := range map[string]string{
		"2026-01-01": "msg=day1",
		"2026-01-02": "msg=day2",
	} {
		data, err := os.ReadFile(datedPath(base, date))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), want) {
			t.Fatalf("log for %s = %q, want %q", date, data, want)
		}
	}
}

func datedPath(basePath, date string) string {
	ext := filepath.Ext(basePath)
	return fmt.Sprintf("%s-%s%s", strings.TrimSuffix(basePath, ext), date, ext)
}
