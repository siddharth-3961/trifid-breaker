package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Candidate represents a decryption that exceeded the fitness threshold.
type Candidate struct {
	Keyword   string
	Period    int
	Score     int
	Ratio     float64
	Plaintext string
}

// AttackConfig holds parameters for the dictionary attack.
type AttackConfig struct {
	MinPeriod int
	MaxPeriod int
	Threshold float64
	Verbose   bool
}

// LoadWordList reads whitespace-separated words (one per line or space-delimited),
// uppercases and deduplicates them, and caps at maxWords if maxWords > 0.
func LoadWordList(path string, maxWords int) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open word list %s: %w", path, err)
	}
	defer f.Close()

	seen := make(map[string]struct{})
	var words []string

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		w := strings.ToUpper(scanner.Text())
		if _, dup := seen[w]; dup {
			continue
		}
		seen[w] = struct{}{}
		words = append(words, w)
		if maxWords > 0 && len(words) >= maxWords {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read word list %s: %w", path, err)
	}
	return words, nil
}

// DictionaryAttack tries every (keyword, period) pair and returns all candidates
// scoring at least cfg.Threshold of the reference English score, sorted best-first.
func DictionaryAttack(
	ciphertext string,
	words []string,
	tg map[string]int,
	refPerTet float64,
	cfg AttackConfig,
	logOut io.Writer,
) ([]Candidate, error) {
	var hits []Candidate

	for n := cfg.MinPeriod; n <= cfg.MaxPeriod; n++ {
		for i, word := range words {
			plain, err := Decipher(ciphertext, word, n)
			if err != nil {
				return nil, err
			}
			score, ratio := ScoreRatio(plain, tg, refPerTet)
			if ratio >= cfg.Threshold {
				hits = append(hits, Candidate{
					Keyword:   word,
					Period:    n,
					Score:     score,
					Ratio:     ratio,
					Plaintext: plain,
				})
			}
			if cfg.Verbose && logOut != nil && i%500 == 0 {
				fmt.Fprintf(logOut, "period=%d progress=%d/%d\n", n, i, len(words))
			}
		}
	}

	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Ratio > hits[j].Ratio
	})
	return hits, nil
}