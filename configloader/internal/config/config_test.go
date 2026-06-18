package config

import (
	"errors"
	"testing"
)

func TestLoadMissing(t *testing.T) {
	_, err := Load("/no/such/file")
	if !errors.Is(err, ErrMissingFile) {
		t.Fatalf("got %v, want ErrMissingFile in chain", err)
	}
}

func TestLoadParseError(t *testing.T) {
	path := writeTemp(t, "good=1\nthisIsbad\n")
	_, err := Load(path)
	var pe *ParseError
	if !errors.As(err, &pe) {
		t.Fatalf("got %v, want *ParseError", err)
	}
	if pe.Line != 2 {
		t.Errorf("line = %d, want 2", pe.Line)
	}
}
