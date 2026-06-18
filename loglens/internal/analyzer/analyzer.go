package analyzer

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Entry is one parsed log line.
type Entry struct {
	Time   time.Time
	Method string
	Path   string
	Status int
	Size   int64
}

type ParseError struct {
	line    string
	message string
}

func (pe *ParseError) Error() string {
	return fmt.Sprintf("Error parsing line: %q because %s", pe.line, pe.message)
}

// ParseLine parses a single log line into an Entry.
// It returns an error describing the problem for malformed lines.
func ParseLine(line string) (Entry, error) {
	fields := strings.Fields(line)
	if len(fields) != 5 {
		return Entry{}, &ParseError{line, "A valid entry must have 5 fields"}
	}

	f0 := fields[0]
	t, err := time.Parse(time.RFC3339, f0)
	if err != nil {
		return Entry{}, &ParseError{line, fmt.Sprintf("The time field: %s must follow the format %s", f0, time.RFC3339)}
	}

	f1 := fields[1]
	method := strings.ToUpper(f1)
	if !isValidHttpMethod(method) {
		return Entry{}, &ParseError{line, fmt.Sprintf("Provided HTTP method: %s is not valid", f1)}
	}

	f2 := fields[2]
	path := f2
	if _, err := url.Parse(path); err != nil {
		return Entry{}, &ParseError{line, fmt.Sprintf("The provided path: %s is not a valid URL path", f2)}
	}

	f3 := fields[3]
	status, err := strconv.Atoi(f3)
	if err != nil || !isValidHttpCode(status) {
		return Entry{}, &ParseError{line, fmt.Sprintf("Provided HTTP status code: %s is not valid", f3)}
	}

	f4 := fields[4]
	size, err := strconv.Atoi(f4)
	if err != nil {
		return Entry{}, &ParseError{line, fmt.Sprintf("Provided response size: %s is not a valid byte size", f4)}
	}
	size64 := int64(size)

	return Entry{t, method, path, status, size64}, nil
}

type StatusClass string

const (
	Status2XX StatusClass = "Status2XX"
	Status4XX StatusClass = "Status4XX"
	Status5XX StatusClass = "Status5XX"
)

// Report holds aggregated statistics for a whole log.
type Report struct {
	TotalRequests  int                 `json:"total_requests"`
	MalformedLines int                 `json:"malformed_lines"`
	TotalBytes     int64               `json:"total_bytes"`
	ByMethod       map[string]int      `json:"by_method"`
	ByStatusClass  map[StatusClass]int `json:"by_status_class"`
	TopPaths       []PathCount         `json:"top_paths"`
}

type PathCount struct {
	Path  string
	Count int
}

// Analyze reads log lines from r rand produces a Report.
func Analyze(r io.Reader, top int) (Report, error) {
	report := Report{ByMethod: make(map[string]int), TopPaths: make([]PathCount, 0), ByStatusClass: make(map[StatusClass]int)}
	paths := make(map[string]int)

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		entry, err := ParseLine(line)
		if err != nil {
			report.MalformedLines++
			continue
		}

		report.TotalRequests++
		report.TotalBytes += entry.Size
		report.ByMethod[entry.Method]++

		var sc StatusClass
		switch []rune(strconv.Itoa(entry.Status))[0] {
		case '2':
			sc = Status2XX
		case '4':
			sc = Status4XX
		case '5':
			sc = Status5XX
		default:
			return Report{}, fmt.Errorf("unknown status class for status code: %d", entry.Status)
		}
		report.ByStatusClass[sc]++

		paths[entry.Path]++
	}
	if err := scanner.Err(); err != nil {
		return Report{}, fmt.Errorf("failed to read because of %w", err)
	}

	setTopFivePaths(&paths, &report, top)
	return report, nil
}

func setTopFivePaths(paths *map[string]int, report *Report, top int) {
	topPaths := slices.SortedFunc(maps.Keys(*paths), func(a, b string) int {
		if (*paths)[b] == (*paths)[a] {
			return strings.Compare(a, b)
		}
		return cmp.Compare((*paths)[b], (*paths)[a])
	})
	for k := range min(top, len(topPaths)) {
		path := topPaths[k]
		report.TopPaths = append(report.TopPaths, PathCount{path, (*paths)[path]})
	}
}

func (r *Report) String() (string, error) {
	bytes, err := json.Marshal(*r)
	if err != nil {
		return "", fmt.Errorf("failed to parse %v because of the error: %w", *r, err)
	}
	return string(bytes), nil
}
