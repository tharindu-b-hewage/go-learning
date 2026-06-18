package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tharindu-b-hewage/gostat/internal/stats"
)

func main() {
	// os.Args[0] is the program name; real args start at [1]
	var input *os.File
	var modeFlag = flag.String("mode", "plain", "output mode")
	switch {
	case len(os.Args) == 1:
		input = os.Stdin
	case len(os.Args) > 1:
		flag.Parse()
		f, err := os.Open(os.Args[1])
		if err != nil {
			fail("cannot open %s: %v", os.Args[1], err)
		}
		defer f.Close()
		input = f
	default:
		fail("usage: gostat [File] [-mode plain/csv]")
	}

	xs, err := readNumbers(input)
	if err != nil {
		fail("reading input: %v", err)
	}

	s, err := stats.Summarize(xs)
	if err != nil {
		fail("%v", err)
	}

	output := fmt.Sprintf("count=%d min=%g max=%g sum=%g mean=%g median=%g\n", s.Count, s.Min, s.Max, s.Sum, s.Mean, s.Median)
	switch *modeFlag {
	case "csv":
		fName := availableName("out.csv")
		f, err := os.Create(fName)
		if err != nil {
			fail("creating output file: %v", err)
		}
		defer f.Close()

		w := csv.NewWriter(f)
		defer w.Flush()

		err = w.Write(s.CsvLine())
		if err != nil {
			fail("writing output csv file: %v", err)
		}
	default:
		fmt.Println(output)
	}

}

func availableName(path string) string {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("%s(%d)%s", base, i, ext)
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
}

// readNumbers parses one float per non-blank line.
func readNumbers(f *os.File) ([]float64, error) {
	var xs []float64
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" {
			continue
		}
		v, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("line %d: %q is not a number", line, text)
		}
		xs = append(xs, v)
	}
	return xs, sc.Err()
}

// fail prints to stderr and exits non-zero.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "gostat: "+format+"\n", args...)
	os.Exit(1)
}
