package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

// readNumbers parses every numeric token from a stream, ignoring blank lines
// and comments. Commas, tabs and spaces are all accepted as separators.
func readNumbers(reader io.Reader) []float64 {
	scanner := bufio.NewScanner(reader)
	var values []float64
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == '\t' || r == ' ' || r == ';'
		})
		for _, field := range fields {
			if value, err := strconv.ParseFloat(field, 64); err == nil {
				values = append(values, value)
			}
		}
	}
	return values
}

// inputNumbers reads numbers from a file path flag or standard input.
func inputNumbers(path string) []float64 {
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		defer file.Close()
		return readNumbers(file)
	}
	return readNumbers(os.Stdin)
}

// readCSV reads rows of numeric fields from a file path or standard input.
func readCSV(path string) [][]float64 {
	var reader io.Reader = os.Stdin
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		defer file.Close()
		reader = file
	}
	scanner := bufio.NewScanner(reader)
	var rows [][]float64
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ",")
		row := make([]float64, 0, len(parts))
		valid := true
		for _, part := range parts {
			value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
			if err != nil {
				valid = false
				break
			}
			row = append(row, value)
		}
		if valid && len(row) > 0 {
			rows = append(rows, row)
		}
	}
	return rows
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func variance(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	m := mean(values)
	total := 0.0
	for _, value := range values {
		total += (value - m) * (value - m)
	}
	return total / float64(len(values)-1)
}

func sortedCopy(values []float64) []float64 {
	result := append([]float64(nil), values...)
	sort.Float64s(result)
	return result
}

// quantile uses linear interpolation between neighbouring sorted values.
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	position := q * float64(len(sorted)-1)
	lower := int(position)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	fraction := position - float64(lower)
	return sorted[lower]*(1-fraction) + sorted[upper]*fraction
}

func pearson(a, b []float64) float64 {
	if len(a) != len(b) || len(a) < 2 {
		return 0
	}
	ma, mb := mean(a), mean(b)
	numerator, left, right := 0.0, 0.0, 0.0
	for i := range a {
		da, db := a[i]-ma, b[i]-mb
		numerator += da * db
		left += da * da
		right += db * db
	}
	if left == 0 || right == 0 {
		return 0
	}
	return numerator / (math.Sqrt(left) * math.Sqrt(right))
}

func outputJSON(value any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
}
