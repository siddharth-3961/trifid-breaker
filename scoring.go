package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LoadTetragrams reads a file of "ABCD, 123" lines into a tetragram frequency map.
func LoadTetragrams(path string) (map[string]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open tetragrams %s: %w", path, err)
	}
	defer f.Close()

	tg := make(map[string]int)
	scanner := bufio.NewScanner(f)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		if len(fields) != 2 {
			return nil, fmt.Errorf("tetragrams %s:%d: expected 'ABCD, count'", path, lineNum)
		}
		tetragram := strings.ToUpper(strings.TrimSpace(fields[0]))
		freq, err := strconv.Atoi(strings.TrimSpace(fields[1]))
		if err != nil {
			return nil, fmt.Errorf("tetragrams %s:%d: invalid frequency: %w", path, lineNum, err)
		}
		tg[tetragram] = freq
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read tetragrams %s: %w", path, err)
	}
	return tg, nil
}

// StripNonLetters uppercases text and keeps only A-Z (matching A-Z-only tetragram tables).
func StripNonLetters(text string) string {
	var b strings.Builder
	b.Grow(len(text))
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c >= 'A' && c <= 'Z' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// Score sums tetragram frequencies across all 4-letter windows in the A-Z letters of text.
// It returns the raw sum and the number of tetragram windows scored.
func Score(text string, tg map[string]int) (total int, windows int) {
	clean := StripNonLetters(text)
	if len(clean) < 4 {
		return 0, 0
	}
	for i := 0; i <= len(clean)-4; i++ {
		if val, ok := tg[clean[i:i+4]]; ok {
			total += val
		}
	}
	return total, len(clean) - 3
}

// ReferenceScorePerTetragram computes the average tetragram score per window of an English reference file.
func ReferenceScorePerTetragram(path string, tg map[string]int) (float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read reference text %s: %w", path, err)
	}
	total, windows := Score(string(data), tg)
	if windows == 0 {
		return 0, fmt.Errorf("reference text %s has fewer than 4 A-Z letters", path)
	}
	return float64(total) / float64(windows), nil
}

// ScoreRatio returns the raw score and its ratio relative to the reference score per tetragram.
func ScoreRatio(text string, tg map[string]int, refPerTet float64) (int, float64) {
	total, windows := Score(text, tg)
	if windows == 0 || refPerTet <= 0 {
		return 0, 0
	}
	perTet := float64(total) / float64(windows)
	return total, perTet / refPerTet
}