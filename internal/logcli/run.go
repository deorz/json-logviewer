package logcli

import (
	"bufio"
	"fmt"
	"io"
)

func Run(in io.Reader, out io.Writer, opts Options) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 10*1024*1024)

	p := NewProcessor(opts)
	for scanner.Scan() {
		line := scanner.Text()
		processed, ok := p.ProcessLine(line)
		if !ok {
			continue
		}
		if _, err := fmt.Fprintln(out, processed); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}
