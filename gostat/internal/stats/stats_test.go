package stats

import (
	"errors"
	"testing"
)

func TestSummarize(t *testing.T) {
	tests := []struct {
		name       string
		in         []float64
		wantMean   float64
		wantMedian float64
		wantErr    error
	}{
		{"odd count", []float64{1, 2, 3}, 2, 2, nil},
		{"even count", []float64{1, 2, 3, 4}, 2.5, 2.5, nil},
		{"single", []float64{42}, 42, 42, nil},
		{"empty", []float64{}, 0, 0, ErrNoData},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Summarize(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return // expected an error. nothing else to test.
			}
			if got.Mean != tt.wantMean {
				t.Errorf("mean = %g, want %g", got.Mean, tt.wantMean)
			}
			if got.Median != tt.wantMedian {
				t.Errorf("median = %g, median %g", got.Median, tt.wantMedian)
			}
		})
	}
}
