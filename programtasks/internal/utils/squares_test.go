package utils

import (
	"context"
	"testing"
)

func TestSumSquares(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{"happy", []int{1, 2, 3}, 14},
		{"happy2", []int{0, -1, 4}, 17},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := SumSquares(context.Background(), tt.nums, 4)
			if got != tt.want {
				t.Errorf("SumSquares() got = %v, want %v", got, tt.want)
			}
		})
	}
}
