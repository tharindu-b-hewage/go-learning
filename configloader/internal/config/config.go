package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrMissingFile = errors.New("config file missing")

type ParseError struct {
	Line int
	Text string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: bad entry %q", e.Line, e.Text)
}

func Load(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load %s: %w", path, ErrMissingFile)
	}
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}
	defer f.Close()

	out := make(map[string]string)
	sc := bufio.NewScanner(f)
	m, err2 := parseText(path, sc, out)
	if err2 != nil {
		return m, err2
	}
	return out, sc.Err()
}

func parseText(path string, sc *bufio.Scanner, out map[string]string) (rslt map[string]string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	for line := 1; sc.Scan(); line++ {
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		k, v, found := strings.Cut(text, "=")
		if !found || k == "" {
			return nil, fmt.Errorf("parse %s: %w", path, &ParseError{Line: line, Text: text})
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return nil, nil
}
