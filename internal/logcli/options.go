package logcli

import (
	"errors"
	"flag"
	"io"
	"strings"
)

type Filter struct {
	Key   string
	Value string
}

type Options struct {
	Filter  *Filter
	Fields  []string
	Pretty  bool
	Color   bool
	NoColor bool
}

func ParseOptions(args []string) (Options, error) {
	fs := flag.NewFlagSet("logcli", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var filterRaw string
	var fieldsRaw string
	opts := Options{NoColor: true}

	fs.StringVar(&filterRaw, "filter", "", "Filter JSON objects by key=value")
	fs.StringVar(&fieldsRaw, "fields", "", "Select fields a,b,c")
	fs.BoolVar(&opts.Pretty, "pretty", false, "Pretty-print JSON output")
	fs.BoolVar(&opts.Color, "color", false, "Enable ANSI colors")
	fs.BoolVar(&opts.NoColor, "no-color", true, "Disable ANSI colors")

	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}

	if opts.Color {
		opts.NoColor = false
	}
	if opts.NoColor {
		opts.Color = false
	}

	if filterRaw != "" {
		filter, err := parseFilter(filterRaw)
		if err != nil {
			return Options{}, err
		}
		opts.Filter = filter
	}

	if fieldsRaw != "" {
		for _, field := range strings.Split(fieldsRaw, ",") {
			field = strings.TrimSpace(field)
			if field == "" {
				continue
			}
			opts.Fields = append(opts.Fields, field)
		}
	}

	return opts, nil
}

func parseFilter(raw string) (*Filter, error) {
	idx := strings.Index(raw, "=")
	if idx <= 0 {
		return nil, errors.New("invalid --filter format, expected key=value")
	}

	key := strings.TrimSpace(raw[:idx])
	value := raw[idx+1:]
	if key == "" {
		return nil, errors.New("invalid --filter format, empty key")
	}

	return &Filter{Key: key, Value: value}, nil
}

func UsageText() string {
	return strings.TrimSpace(`Usage: logcli [flags]

Flags:
  --filter key=value   Filter JSON object by one key/value
  --fields a,b,c       Output only selected fields
  --pretty             Pretty-print JSON output
  --color              Enable ANSI colors
  --no-color           Disable ANSI colors (default true)
`)
}
