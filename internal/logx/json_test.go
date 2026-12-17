package logx

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestJSONLogLine(t *testing.T) {
	var out bytes.Buffer
	SetOutput(&out)
	SetJSON(true)
	t.Cleanup(func() {
		SetJSON(false)
		SetOutput(os.Stderr)
	})

	Warn("quote \" and %d", 7)

	line := strings.TrimSuffix(out.String(), "\n")
	if strings.Contains(line, "\n") {
		t.Fatalf("a JSON log line must be a single line: %q", out.String())
	}
	var got struct {
		Time  string `json:"time"`
		Level string `json:"level"`
		Msg   string `json:"msg"`
	}
	if err := json.Unmarshal([]byte(line), &got); err != nil {
		t.Fatalf("not JSON: %q: %v", line, err)
	}
	if got.Level != "WARN" || got.Msg != "quote \" and 7" {
		t.Fatalf("unexpected line %+v", got)
	}
	if _, err := time.Parse(time.RFC3339, got.Time); err != nil {
		t.Fatalf("bad time %q: %v", got.Time, err)
	}
}

func TestTextLogLineIsTheDefault(t *testing.T) {
	var out bytes.Buffer
	SetOutput(&out)
	t.Cleanup(func() { SetOutput(os.Stderr) })

	Info("hello")

	if !strings.HasSuffix(out.String(), " INFO  hello\n") || strings.HasPrefix(out.String(), "{") {
		t.Fatalf("unexpected text line %q", out.String())
	}
}
