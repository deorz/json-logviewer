package logcli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TylerBrock/colorjson"
)

type Processor struct {
	opts Options
}

func NewProcessor(opts Options) *Processor {
	return &Processor{opts: opts}
}

func (p *Processor) ProcessLine(line string) (string, bool) {
	var parsed any
	if err := json.Unmarshal([]byte(line), &parsed); err != nil {
		if p.opts.Filter != nil || len(p.opts.Fields) > 0 {
			return "", false
		}
		return line, true
	}

	if p.opts.Filter != nil {
		val, ok := getByPath(parsed, p.opts.Filter.Key)
		if !ok || valueToString(val) != p.opts.Filter.Value {
			return "", false
		}
	}

	if len(p.opts.Fields) > 0 {
		parts := make([]string, 0, len(p.opts.Fields))
		for _, field := range p.opts.Fields {
			val, ok := getByPath(parsed, field)
			if !ok {
				parts = append(parts, "")
				continue
			}
			parts = append(parts, valueToString(val))
		}
		return strings.Join(parts, " "), true
	}

	var out []byte
	var err error
	if p.opts.Pretty {
		out, err = json.MarshalIndent(parsed, "", "  ")
	} else {
		out, err = json.Marshal(parsed)
	}
	if err != nil {
		return line, true
	}

	if p.opts.Color {
		colored, err := colorizeJSON(parsed, p.opts.Pretty)
		if err != nil {
			return line, true
		}
		return colored, true
	}
	return string(out), true
}

func getByPath(v any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	current := v
	for _, p := range parts {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		next, ok := obj[p]
		if !ok {
			return nil, false
		}
		current = next
	}
	return current, true
}

func valueToString(v any) string {
	switch vv := v.(type) {
	case nil:
		return "null"
	case string:
		return vv
	case float64:
		if vv == float64(int64(vv)) {
			return fmt.Sprintf("%d", int64(vv))
		}
		return fmt.Sprintf("%v", vv)
	case bool:
		if vv {
			return "true"
		}
		return "false"
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprintf("%v", v)
		}
		return string(b)
	}
}

func colorizeJSON(v any, pretty bool) (string, error) {
	formatter := colorjson.NewFormatter()
	if pretty {
		formatter.Indent = 2
	}
	out, err := formatter.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
