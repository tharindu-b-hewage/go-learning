package main

import "testing"

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	if got != 5 {
		t.Errorf("got %d, want 5", got)
	}
}

func Add(a, b int) int { return a + b }
