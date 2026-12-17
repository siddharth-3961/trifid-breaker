# trifid-breaker

A lightweight Go tool for encrypting, decrypting, and mounting a dictionary attack against 27-character [Trifid ciphers](https://en.wikipedia.org/wiki/Trifid_cipher), originally written for the National Cipher Challenge.

## How the Trifid Cipher Works

The Trifid cipher (invented by Félix Delastelle) combines substitution with fractionation across a $3 \times 3 \times 3$ cube:

1. **Keyed cube:** A keyword fills the first slots of a 27-character alphabet (`A–Z` plus space `' '`), followed by the remaining letters in order. Each symbol has a 3-digit base-3 coordinate `(grid, row, column)` where `index = 9*grid + 3*row + column`.
2. **Fractionation (period $n$):** Plaintext is split into blocks of length $n$ (with a shorter final block if $n \nmid L$). Within each block, the three coordinates of each character are written vertically in three rows of length $n$, then read off horizontally in triples.
3. **Re-substitution:** Each new triple is mapped back through the same cube to produce ciphertext. Because each ciphertext symbol mixes coordinates from up to three plaintext symbols, simple monographic frequency analysis fails.

Decryption reverses the process: expand each block of $k$ ciphertext characters into $3k$ digits, split into three rows of length $k$, and read vertically.

## Fitness Function and the 80% Threshold

For each candidate `(keyword, period)` pair, `trifid-breaker` decrypts the ciphertext, strips spaces to match an `A–Z` tetragram frequency table, and sums the frequencies of all overlapping 4-letter windows.

Rather than tuning a raw score cutoff for every message length, the candidate's average score per tetragram is divided by the average score per tetragram of a reference English text. Candidates reaching at least **80%** (`-threshold 0.80`) are reported, sorted by score ratio.

**Why 80% is reasonable—and where it breaks down:**
* **Why it works:** Wrong keys scramble coordinates across the cube, producing near-uniform random tetragrams that typically score under 10–15% of English. Genuine English passages usually land between 85% and 115% of the reference, leaving a wide margin around 80%.
* **Raw-count dominance:** Summing raw counts rather than log-probabilities lets a few ultra-common tetragrams (`TION`, `THER`, `THAT`) dominate the score, whereas rare valid tetragrams contribute almost nothing.
* **Short ciphertexts:** On very short texts (under ~60 characters), natural variance in English tetragram frequency is high, so true plaintexts can dip below 80%.
* **Domain shift:** Technical text, proper nouns, or non-standard prose may score lower than the reference corpus.

## Scope and Limitations

This is a **keyword dictionary attack**, not a general key search. It only recovers keys whose cube is generated from a word in the supplied dictionary/wordlist and whose period lies in `[-min-period, -max-period]`. Arbitrary 27-character permutations ($27! \approx 1.09 \times 10^{28}$ keys) are out of scope.

## Usage

Requires Go 1.22+ (standard library only, no external dependencies).

Run the test suite:

```bash
go test -v ./...
```

Generate a self-contained test ciphertext:

```bash
go run . -encrypt -keyword CAMBRIDGE -period 7 \
  -text "THE QUICK BROWN FOX JUMPS OVER THE LAZY DOG AND THEN RUNS BACK THROUGH THE WOODS" \
  > example_ciphertext.txt
```

Attack the ciphertext (requires a dictionary, a tetragram file, and an English reference text):

```bash
go run . \
  -input example_ciphertext.txt \
  -dict google-10000-english.txt \
  -tetragrams tetragrams.txt \
  -reference referenceText.txt \
  -max-words 1000 \
  -min-period 2 \
  -max-period 19 \
  -threshold 0.80
```

Example output:

```
keyword=CAMBRIDGE        period= 7 ratio=0.942 score=21480
THE QUICK BROWN FOX JUMPS OVER THE LAZY DOG AND THEN RUNS BACK THROUGH THE WOODS
```

## Data Provenance

Large corpus files are intentionally excluded from this repository. Before running the attack, supply three text files:

* `google-10000-english.txt` — Most-common English words, one per line (commonly sourced from `first20hours/google-10000-english`, MIT licence).

* `tetragrams.txt` — `ABCD, count` lines of 4-letter English frequencies (from Peter Norvig's n-gram counts).

* `referenceText.txt` — Any clean public-domain English prose (e.g. a Project Gutenberg chapter) used only to calibrate the per-tetragram baseline.

## Future Work

* **General key search**: Hill-climbing or simulated annealing over arbitrary 27-character cube permutations (swapping pairs of entries to escape the dictionary restriction).

* **Log-probability scoring**: Replace raw frequency sums with $\sum \log P(\text{tetragram})$ plus a small floor for unseen tetragrams, which handles rare words and short ciphertexts more reliably.

* **Parallelism**: Partition periods or dictionary chunks across Go worker goroutines (`runtime.NumCPU()`).