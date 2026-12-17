package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("trifid-breaker", flag.ContinueOnError)

	// Shared / encrypt mode flags
	encryptMode := fs.Bool("encrypt", false, "encrypt mode instead of attacking a ciphertext")
	inputPath := fs.String("input", "ciphertext.txt", "path to input text file")
	textArg := fs.String("text", "", "inline text for -encrypt (overrides -input)")
	keyword := fs.String("keyword", "", "keyword for -encrypt")
	period := fs.Int("period", 5, "period n for -encrypt")

	// Attack mode flags
	dictPath := fs.String("dict", "google-10000-english.txt", "path to dictionary or word list")
	tgPath := fs.String("tetragrams", "tetragrams.txt", "path to tetragram frequency file")
	refPath := fs.String("reference", "referenceText.txt", "path to reference English text")
	maxWords := fs.Int("max-words", 1000, "maximum words to load from dictionary (0 = all)")
	minPeriod := fs.Int("min-period", 2, "minimum period to test")
	maxPeriod := fs.Int("max-period", 19, "maximum period to test")
	threshold := fs.Float64("threshold", 0.80, "minimum score ratio vs reference English")
	verbose := fs.Bool("verbose", false, "print progress updates to stderr")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if *encryptMode {
		if *keyword == "" {
			return fmt.Errorf("-keyword is required in -encrypt mode")
		}
		raw := *textArg
		if raw == "" {
			b, err := os.ReadFile(*inputPath)
			if err != nil {
				return fmt.Errorf("read input %s: %w", *inputPath, err)
			}
			raw = string(b)
		}
		plain := Sanitize(raw)
		ct, err := Encrypt(plain, *keyword, *period)
		if err != nil {
			return err
		}
		fmt.Println(ct)
		return nil
	}

	rawCT, err := os.ReadFile(*inputPath)
	if err != nil {
		return fmt.Errorf("read ciphertext %s: %w", *inputPath, err)
	}
	ciphertext := Sanitize(strings.TrimRight(string(rawCT), "\r\n"))
	if len(ciphertext) == 0 {
		return fmt.Errorf("ciphertext %s is empty after sanitising", *inputPath)
	}

	tg, err := LoadTetragrams(*tgPath)
	if err != nil {
		return err
	}
	refPerTet, err := ReferenceScorePerTetragram(*refPath, tg)
	if err != nil {
		return err
	}
	words, err := LoadWordList(*dictPath, *maxWords)
	if err != nil {
		return err
	}

	cfg := AttackConfig{
		MinPeriod: *minPeriod,
		MaxPeriod: *maxPeriod,
		Threshold: *threshold,
		Verbose:   *verbose,
	}
	hits, err := DictionaryAttack(ciphertext, words, tg, refPerTet, cfg, os.Stderr)
	if err != nil {
		return err
	}

	if len(hits) == 0 {
		fmt.Fprintln(os.Stderr, "no candidates met the threshold")
		return nil
	}
	for _, h := range hits {
		fmt.Printf("keyword=%-16s period=%2d ratio=%.3f score=%d\n%s\n\n",
			h.Keyword, h.Period, h.Ratio, h.Score, h.Plaintext)
	}
	return nil
}