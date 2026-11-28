package main

import (
	"testing"
)

func TestMovingAverage(t *testing.T) {
	result := movingAverage([]float64{1, 2, 3, 4}, 2)
	if len(result) != 3 || result[0] != 1.5 || result[2] != 3.5 {
		t.Fatalf("unexpected moving average: %v", result)
	}
}

func TestTrendSlope(t *testing.T) {
	if slope := trendSlope([]float64{1, 2, 3, 4, 5}); slope != 1 {
		t.Fatalf("expected slope 1, got %v", slope)
	}
}

func TestMovingAverageInvalidWindow(t *testing.T) {
	if movingAverage([]float64{1, 2}, 0) != nil {
		t.Fatal("window must be positive")
	}
}
