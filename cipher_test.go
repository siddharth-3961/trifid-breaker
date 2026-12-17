package main

import "testing"

func TestFillGrid(t *testing.T) {
	grid := fillGrid("felix")
	want := "FELIXABCDGHJKMNOPQRSTUVWYZ "
	if string(grid) != want {
		t.Fatalf("fillGrid(\"felix\") = %q, want %q", string(grid), want)
	}
}

func TestEncryptDecipherKnownVector(t *testing.T) {
	// Hand-worked example with keyword "FELIX" and period 5:
	// H=(1,0,1) E=(0,0,1) L=(0,0,2) L=(0,0,2) O=(1,2,0)
	// Rows: 10001 | 00002 | 11220 -> triples (1,0,0)=G (0,1,0)=I (0,0,0)=F (2,1,1)=V (2,2,0)=Y
	ct, err := Encrypt("HELLO", "FELIX", 5)
	if err != nil {
		t.Fatalf("Encrypt error: %v", err)
	}
	if ct != "GIFVY" {
		t.Fatalf("Encrypt(\"HELLO\", \"FELIX\", 5) = %q, want \"GIFVY\"", ct)
	}

	pt, err := Decipher(ct, "FELIX", 5)
	if err != nil {
		t.Fatalf("Decipher error: %v", err)
	}
	if pt != "HELLO" {
		t.Fatalf("Decipher(%q, \"FELIX\", 5) = %q, want \"HELLO\"", ct, pt)
	}
}

func TestEncryptDecipherRoundTrip(t *testing.T) {
	plain := "THE QUICK BROWN FOX JUMPS OVER THE LAZY DOG"
	keywords := []string{"CIPHER", "CAMBRIDGE", "PLAYFAIR", "ZZZ"}
	periods := []int{2, 5, 7, 13, len(plain)} // includes partial final blocks

	for _, kw := range keywords {
		for _, n := range periods {
			ct, err := Encrypt(plain, kw, n)
			if err != nil {
				t.Fatalf("Encrypt(%q, %d) error: %v", kw, n, err)
			}
			pt, err := Decipher(ct, kw, n)
			if err != nil {
				t.Fatalf("Decipher(%q, %d) error: %v", kw, n, err)
			}
			if pt != plain {
				t.Fatalf("round-trip mismatch for kw=%q n=%d: got %q", kw, n, pt)
			}
		}
	}
}

func TestCipherInvalidInputs(t *testing.T) {
	if _, err := Encrypt("HELLO", "KEY", 0); err == nil {
		t.Fatal("expected error for period 0")
	}
	if _, err := Decipher("HELLO!", "KEY", 5); err == nil {
		t.Fatal("expected error for unsupported character '!'")
	}
}