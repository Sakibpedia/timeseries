package main

import (
	"flag"
	"math"
)

func movingAverage(values []float64, window int) []float64 {
	if window < 1 || len(values) < window {
		return nil
	}
	result := make([]float64, 0, len(values)-window+1)
	for start := 0; start+window <= len(values); start++ {
		total := 0.0
		for _, value := range values[start : start+window] {
			total += value
		}
		result = append(result, math.Round(total/float64(window)*10000)/10000)
	}
	return result
}

func trendSlope(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	x := make([]float64, len(values))
	for index := range x {
		x[index] = float64(index)
	}
	mx, my := mean(x), mean(values)
	numerator, denominator := 0.0, 0.0
	for index, value := range values {
		numerator += (x[index] - mx) * (value - my)
		denominator += (x[index] - mx) * (x[index] - mx)
	}
	if denominator == 0 {
		return 0
	}
	return math.Round(numerator/denominator*10000) / 10000
}

func main() {
	flagFile := flag.String("f", "", "input file")
	window := flag.Int("window", 3, "moving average window")
	flag.Parse()
	values := inputNumbers(*flagFile)
	outputJSON(map[string]any{
		"slope":          trendSlope(values),
		"moving_average": movingAverage(values, *window),
	})
}
