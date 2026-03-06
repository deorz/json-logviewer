package logcli

import (
	"errors"
	"flag"
	"testing"
)

func TestParseOptions_Defaults(t *testing.T) {
	opts, err := ParseOptions(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.Color {
		t.Fatalf("expected Color=false by default")
	}
	if !opts.NoColor {
		t.Fatalf("expected NoColor=true by default")
	}
	if opts.Pretty {
		t.Fatalf("expected Pretty=false by default")
	}
}

func TestParseOptions_ColorOverridesNoColor(t *testing.T) {
	opts, err := ParseOptions([]string{"--no-color", "--color"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !opts.Color {
		t.Fatalf("expected Color=true")
	}
	if opts.NoColor {
		t.Fatalf("expected NoColor=false when --color is set")
	}
}

func TestParseOptions_FilterAndFields(t *testing.T) {
	opts, err := ParseOptions([]string{"--filter", "context.userId=123", "--fields", "timestamp,message,context.userId"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if opts.Filter == nil {
		t.Fatalf("expected filter to be parsed")
	}
	if opts.Filter.Key != "context.userId" || opts.Filter.Value != "123" {
		t.Fatalf("unexpected filter: %+v", opts.Filter)
	}

	want := []string{"timestamp", "message", "context.userId"}
	if len(opts.Fields) != len(want) {
		t.Fatalf("unexpected fields len: %d", len(opts.Fields))
	}
	for i := range want {
		if opts.Fields[i] != want[i] {
			t.Fatalf("field %d: got %q want %q", i, opts.Fields[i], want[i])
		}
	}
}

func TestParseOptions_InvalidFilter(t *testing.T) {
	_, err := ParseOptions([]string{"--filter", "level"})
	if err == nil {
		t.Fatalf("expected error for invalid filter format")
	}
}

func TestParseOptions_Help(t *testing.T) {
	_, err := ParseOptions([]string{"--help"})
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp, got: %v", err)
	}
}
