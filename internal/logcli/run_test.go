package logcli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_StreamMixedInput(t *testing.T) {
	input := strings.Join([]string{
		`{"level":"INFO","message":"a"}`,
		`not-json`,
		`{"level":"ERROR","message":"b"}`,
	}, "\n")

	opts := Options{Filter: &Filter{Key: "level", Value: "ERROR"}}
	var out bytes.Buffer
	err := Run(strings.NewReader(input), &out, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := strings.TrimSpace(out.String())
	if !strings.Contains(got, `"level":"ERROR"`) {
		t.Fatalf("expected ERROR line, got: %q", got)
	}
	if strings.Contains(got, "not-json") {
		t.Fatalf("expected non-json to be dropped under filter, got: %q", got)
	}
}
