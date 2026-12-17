package main

import (
	"errors"
	"fmt"
	"strings"
)

const alphabetSize = 27

// Sanitize uppercases input and keeps only the 27 valid Trifid characters (A-Z and space).
func Sanitize(input string) string {
	var b strings.Builder
	b.Grow(len(input))
	for i := 0; i < len(input); i++ {
		c := input[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if (c >= 'A' && c <= 'Z') || c == ' ' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// fillGrid builds the 27-character 3x3x3 key grid: unique uppercase letters
// from keyword, followed by the remaining A-Z letters, with space in slot 26.
func fillGrid(keyword string) []byte {
	var seen [26]bool
	grid := make([]byte, 0, alphabetSize)

	for i := 0; i < len(keyword); i++ {
		c := keyword[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c >= 'A' && c <= 'Z' && !seen[c-'A'] {
			seen[c-'A'] = true
			grid = append(grid, c)
		}
	}

	for i := 0; i < 26; i++ {
		if !seen[i] {
			grid = append(grid, byte('A'+i))
		}
	}

	grid = append(grid, ' ') // 27th character (index 26)
	return grid
}

// buildLookup maps each ASCII byte to its index in grid, or -1 if absent.
func buildLookup(grid []byte) [256]int {
	var lookup [256]int
	for i := range lookup {
		lookup[i] = -1
	}
	for i, ch := range grid {
		lookup[ch] = i
	}
	return lookup
}

func coordinates(idx int) (grid, row, column int) {
	grid = idx / 9
	row = (idx - grid*9) / 3
	column = idx - grid*9 - row*3
	return grid, row, column
}

func gridIndex(g, r, c int) int {
	return 9*g + 3*r + c
}

// Encrypt encrypts plaintext under the Trifid cipher with the given keyword and period n.
func Encrypt(plaintext, keyword string, n int) (string, error) {
	if n <= 0 {
		return "", errors.New("period n must be positive")
	}
	if len(plaintext) == 0 {
		return "", nil
	}

	grid := fillGrid(keyword)
	lookup := buildLookup(grid)

	var out strings.Builder
	out.Grow(len(plaintext))

	// Process in blocks of size n (the final block may be shorter).
	for start := 0; start < len(plaintext); start += n {
		end := start + n
		if end > len(plaintext) {
			end = len(plaintext)
		}
		k := end - start

		// Lay out the 3 coordinate rows sequentially in one flat slice:
		// [g_0..g_{k-1}, r_0..r_{k-1}, c_0..c_{k-1}].
		stream := make([]byte, 3*k)
		for j := 0; j < k; j++ {
			idx := lookup[plaintext[start+j]]
			if idx < 0 {
				return "", fmt.Errorf("invalid character %q at position %d", plaintext[start+j], start+j)
			}
			g, r, c := coordinates(idx)
			stream[j] = byte(g)
			stream[k+j] = byte(r)
			stream[2*k+j] = byte(c)
		}

		// Read off triples of consecutive digits horizontally.
		for j := 0; j < k; j++ {
			idx := gridIndex(int(stream[3*j]), int(stream[3*j+1]), int(stream[3*j+2]))
			out.WriteByte(grid[idx])
		}
	}

	return out.String(), nil
}

// Decipher decrypts ciphertext under the Trifid cipher with the given keyword and period n.
func Decipher(ciphertext, keyword string, n int) (string, error) {
	if n <= 0 {
		return "", errors.New("period n must be positive")
	}
	if len(ciphertext) == 0 {
		return "", nil
	}

	grid := fillGrid(keyword)
	lookup := buildLookup(grid)

	var out strings.Builder
	out.Grow(len(ciphertext))

	for start := 0; start < len(ciphertext); start += n {
		end := start + n
		if end > len(ciphertext) {
			end = len(ciphertext)
		}
		k := end - start

		// Recover the 3*k digit stream from the k ciphertext characters.
		stream := make([]byte, 3*k)
		for j := 0; j < k; j++ {
			idx := lookup[ciphertext[start+j]]
			if idx < 0 {
				return "", fmt.Errorf("invalid character %q at position %d", ciphertext[start+j], start+j)
			}
			g, r, c := coordinates(idx)
			stream[3*j] = byte(g)
			stream[3*j+1] = byte(r)
			stream[3*j+2] = byte(c)
		}

		// Split the stream into three rows of length k and read vertically.
		for j := 0; j < k; j++ {
			idx := gridIndex(int(stream[j]), int(stream[k+j]), int(stream[2*k+j]))
			out.WriteByte(grid[idx])
		}
	}

	return out.String(), nil
}