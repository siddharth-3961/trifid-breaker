package main

import "testing"

func TestScoreIncludesFinalTetragram(t *testing.T) {
	tg := map[string]int{
		"THEQ": 10,
		"HEQU": 20,
		"EQUI": 30,
	}
	// 6 letters -> 3 windows: THEQ, HEQU, EQUI.
	// The original loop (i < len-4) would have missed EQUI.
	score, windows := Score("THEQUI", tg)
	if windows != 3 || score != 60 {
		t.Fatalf("Score(\"THEQUI\") = (%d, %d), want (60, 3)", score, windows)
	}
}

func TestScoreShortAndSpacedStrings(t *testing.T) {
	tg := map[string]int{"ABCD": 42}
	if score, windows := Score("ABC", tg); score != 0 || windows != 0 {
		t.Fatalf("Score(\"ABC\") = (%d, %d), want (0, 0)", score, windows)
	}
	// Spaces are stripped before scoring against A-Z tetragrams.
	if score, windows := Score("AB CD", tg); score != 42 || windows != 1 {
		t.Fatalf("Score(\"AB CD\") = (%d, %d), want (42, 1)", score, windows)
	}
}

func TestDictionaryAttackFindsKey(t *testing.T) {
	plain := "THE QUICK BROWN FOX JUMPS OVER THE LAZY DOG"
	clean := StripNonLetters(plain)

	// Build a minimal synthetic tetragram table from the plaintext.
	tg := make(map[string]int)
	for i := 0; i <= len(clean)-4; i++ {
		tg[clean[i:i+4]] = 100
	}
	refPerTet := 100.0

	ct, err := Encrypt(plain, "CAMBRIDGE", 7)
	if err != nil {
		t.Fatalf("Encrypt error: %v", err)
	}

	words := []string{"ALPHA", "BRAVO", "CAMBRIDGE", "DELTA"}
	cfg := AttackConfig{MinPeriod: 5, MaxPeriod: 9, Threshold: 0.80}
	hits, err := DictionaryAttack(ct, words, tg, refPerTet, cfg, nil)
	if err != nil {
		t.Fatalf("DictionaryAttack error: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("expected at least one hit, got 0")
	}
	if hits[0].Keyword != "CAMBRIDGE" || hits[0].Period != 7 || hits[0].Plaintext != plain {
		t.Fatalf("unexpected top hit: %+v", hits[0])
	}
}