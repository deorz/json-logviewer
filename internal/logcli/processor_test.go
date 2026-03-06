package logcli

import (
	"strings"
	"testing"
)

func TestProcessor_InvalidJSONPassThrough(t *testing.T) {
	p := NewProcessor(Options{})
	out, ok := p.ProcessLine("not json")
	if !ok {
		t.Fatalf("expected line to be emitted")
	}
	if out != "not json" {
		t.Fatalf("got %q", out)
	}
}

func TestProcessor_FilterNestedKey(t *testing.T) {
	opts := Options{Filter: &Filter{Key: "context.userId", Value: "123"}}
	p := NewProcessor(opts)

	_, ok := p.ProcessLine(`{"context":{"userId":456},"message":"skip"}`)
	if ok {
		t.Fatalf("expected line to be filtered out")
	}

	out, ok := p.ProcessLine(`{"context":{"userId":123},"message":"keep"}`)
	if !ok {
		t.Fatalf("expected line to pass filter")
	}
	if !strings.Contains(out, `"keep"`) {
		t.Fatalf("unexpected output: %s", out)
	}
}

func TestProcessor_FieldsOutputOrder(t *testing.T) {
	opts := Options{Fields: []string{"timestamp", "context.userId", "message"}}
	p := NewProcessor(opts)

	out, ok := p.ProcessLine(`{"timestamp":"2026-03-05T10:00:00Z","message":"hello","context":{"userId":42}}`)
	if !ok {
		t.Fatalf("expected line to be emitted")
	}
	if out != "2026-03-05T10:00:00Z 42 hello" {
		t.Fatalf("got %q", out)
	}
}

func TestProcessor_PrettyJSON(t *testing.T) {
	opts := Options{Pretty: true}
	p := NewProcessor(opts)
	out, ok := p.ProcessLine(`{"a":1,"b":2}`)
	if !ok {
		t.Fatalf("expected line to be emitted")
	}
	if !strings.Contains(out, "\n") {
		t.Fatalf("expected pretty output with newlines: %q", out)
	}
}

func TestProcessor_ColorOutput(t *testing.T) {
	opts := Options{Color: true}
	p := NewProcessor(opts)
	out, ok := p.ProcessLine(`{"message":"hello","ok":true}`)
	if !ok {
		t.Fatalf("expected line to be emitted")
	}
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("expected ANSI color sequences in output: %q", out)
	}
}
