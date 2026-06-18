package stats

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
)

// ErrNoData is returned when there are no samples to summarizes.
var ErrNoData = errors.New("stats: no data")

// Summary holds the computed statistics.
type Summary struct {
	Count     int
	Min, Max  float64
	Sum, Mean float64
	Median    float64
}

// Summarize computes statistics over xs. It returns ErrNoData if xs is empty.
func Summarize(xs []float64) (Summary, error) {
	if len(xs) == 0 {
		return Summary{}, ErrNoData
	}

	// copy before sorting so we don't mutate the caller's slice.
	sorted := make([]float64, len(xs))
	copy(sorted, xs)
	sort.Float64s(sorted)

	s := Summary{
		Count: len(sorted),
		Min:   sorted[0],
		Max:   sorted[len(sorted)-1],
	}
	for _, v := range sorted {
		s.Sum += v
	}
	s.Mean = s.Sum / float64(s.Count)
	s.Median = median(sorted)
	return s, nil
}

func (s *Summary) CsvLine() []string {
	return []string{strconv.Itoa(s.Count), fmt.Sprintf("%v", s.Min), fmt.Sprintf("%v", s.Max), fmt.Sprintf("%v", s.Sum), fmt.Sprintf("%v", s.Mean), fmt.Sprintf("%v", s.Median)}
}

// median assumes xs is already sorted and non-empty.
func median(xs []float64) float64 {
	n := len(xs)
	if n%2 == 1 {
		return xs[n/2]
	}
	return (xs[n/2-1] + xs[n/2]) / 2
}
