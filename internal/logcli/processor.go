package logcli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	colorReset = "\x1b[0m"
	colorKey   = "\x1b[36m"
	colorValue = "\x1b[32m"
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
		return colorizeJSON(parsed, p.opts.Pretty), true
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

func colorizeJSON(v any, pretty bool) string {
	var b bytes.Buffer
	writeColored(&b, v, pretty, 0)
	return b.String()
}

func writeColored(b *bytes.Buffer, v any, pretty bool, depth int) {
	switch vv := v.(type) {
	case map[string]any:
		b.WriteByte('{')
		if pretty && len(vv) > 0 {
			b.WriteByte('\n')
		}
		i := 0
		for k, val := range vv {
			if pretty {
				b.WriteString(strings.Repeat("  ", depth+1))
			}
			b.WriteString(colorKey)
			b.WriteString(fmt.Sprintf("%q", k))
			b.WriteString(colorReset)
			b.WriteByte(':')
			if pretty {
				b.WriteByte(' ')
			}
			writeColored(b, val, pretty, depth+1)
			i++
			if i < len(vv) {
				b.WriteByte(',')
			}
			if pretty {
				b.WriteByte('\n')
			}
		}
		if pretty && len(vv) > 0 {
			b.WriteString(strings.Repeat("  ", depth))
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, item := range vv {
			if i > 0 {
				b.WriteByte(',')
				if pretty {
					b.WriteByte(' ')
				}
			}
			writeColored(b, item, pretty, depth+1)
		}
		b.WriteByte(']')
	case string:
		b.WriteString(colorValue)
		b.WriteString(fmt.Sprintf("%q", vv))
		b.WriteString(colorReset)
	case float64:
		b.WriteString(colorValue)
		if vv == float64(int64(vv)) {
			b.WriteString(fmt.Sprintf("%d", int64(vv)))
		} else {
			b.WriteString(fmt.Sprintf("%v", vv))
		}
		b.WriteString(colorReset)
	case bool:
		b.WriteString(colorValue)
		if vv {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		b.WriteString(colorReset)
	case nil:
		b.WriteString(colorValue)
		b.WriteString("null")
		b.WriteString(colorReset)
	default:
		raw, _ := json.Marshal(vv)
		b.WriteString(colorValue)
		b.Write(raw)
		b.WriteString(colorReset)
	}
}
