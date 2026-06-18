package analyzer

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseLine(t *testing.T) {
	t1, _ := time.Parse(time.RFC3339, "2026-06-01T10:15:04Z")

	tests := []struct {
		name    string
		in      string
		want    Entry
		isError bool
	}{
		{"valid", "2026-06-01T10:15:04Z GET /index.html 200 512", Entry{
			t1,
			"GET", "/index.html",
			200,
			512,
		}, false},
		{"A line with four fields (no path)", "2026-06-01T10:15:04Z GET 200 512", Entry{
			t1,
			"GET", "/index.html",
			200,
			512,
		}, true},
		{"A line with non-numeric size", "2026-06-01T10:15:04Z GET /index.html 200 5QQ12", Entry{
			t1,
			"GET", "/index.html",
			200,
			512,
		}, true},
		{"A line with invalid timestamp", "INVALID2026-06-01T10:15:04Z GET /index.html 200 512", Entry{
			t1,
			"GET", "/index.html",
			200,
			512,
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLine(tt.in)
			if tt.isError {
				if err == nil {
					t.Fatalf("ParseLine(%q) expected error", tt.in)
				}
				t.Logf("ParseLine(%q) got error: %v", tt.in, err)
				return
			}
			if got != tt.want {
				t.Fatalf("%s test wanted %v but got %v", tt.name, tt.want, got)
			}
		})
	}
}

func TestAnalyze(t *testing.T) {
	tests := []struct {
		name string
		in   string
		top  int
		want Report
	}{
		{
			"valid",
			"2026-06-01T10:15:04Z GET /index.html 200 512\n2026-06-01T10:15:09Z POST /api/login 401 87\n2026-06-01T10:16:22Z GET /api/login 200 10240",
			5,
			Report{
				3, 0, 10839,
				map[string]int{"GET": 2, "POST": 1},
				map[StatusClass]int{"Status2XX": 2, "Status4XX": 1},
				[]PathCount{{"/api/login", 2}, PathCount{"/index.html", 1}},
			},
		},
		{
			"tie-breaker on path",
			"2026-06-01T10:15:04Z GET /index.html 200 512\n2026-06-01T10:15:09Z POST /zpi/login 401 87\n2026-06-01T10:16:22Z GET /zpi/login 200 10240\n2026-06-01T10:16:22Z GET /index.html 401 0",
			5,
			Report{
				4, 0, 10839,
				map[string]int{"GET": 3, "POST": 1},
				map[StatusClass]int{"Status2XX": 2, "Status4XX": 2},
				[]PathCount{{"/index.html", 2}, {"/zpi/login", 2}},
			},
		},
		{
			"top 1",
			"2026-06-01T10:15:04Z GET /index.html 200 512\n2026-06-01T10:15:09Z POST /api/login 401 87\n2026-06-01T10:16:22Z GET /api/login 200 10240",
			1,
			Report{
				3, 0, 10839,
				map[string]int{"GET": 2, "POST": 1},
				map[StatusClass]int{"Status2XX": 2, "Status4XX": 1},
				[]PathCount{{"/api/login", 2}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report, err := Analyze(strings.NewReader(tt.in), tt.top)
			if err != nil {
				t.Fatalf("Analyze(%q) got error: %v", tt.in, err)
			}
			if !reflect.DeepEqual(report, tt.want) {
				t.Fatalf("Analyze(%q): got %v, want %v", tt.in, report, tt.want)
			}
		})
	}
}
