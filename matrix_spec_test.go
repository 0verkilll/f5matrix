// SPDX-License-Identifier: MIT
// Copyright (C) 2026 0verkilll

// Package f5matrix — spec-vector tests that pin the F5 matrix-encoding
// parameters to the values published in Westfeld's 2001 paper
// ("F5 — A Steganographic Algorithm: High Capacity Despite Better
// Steganalysis"), Table 1.
//
// These tests exist independently of the structural tests in matrix_test.go
// so that a future refactor of CodeWordLength (or any helper that derives
// (k, n, message_bits_per_codeword, coefs_per_codeword) from k) is forced
// to stay compatible with the paper's canonical numbers.
package f5matrix

import "testing"

// TestCodeWordLength_F5SpecTable1 pins CodeWordLength(k) to the n values
// published in Westfeld's 2001 paper, Table 1. These are the canonical
// (1, n, k) code-word lengths for k in [1..8]: n = 2^k - 1.
//
// This duplicates coverage with TestCodeWordLength in matrix_test.go on
// purpose — the structural test checks the formula, this test checks the
// spec. If someone ever "optimizes" CodeWordLength into a lookup table or
// bit trick, both tests still have to pass.
func TestCodeWordLength_F5SpecTable1(t *testing.T) {
	// Westfeld 2001, Table 1, column "n = 2^k - 1".
	specTable := []struct {
		k int
		n int
	}{
		{1, 1},
		{2, 3},
		{3, 7},
		{4, 15},
		{5, 31},
		{6, 63},
		{7, 127},
		{8, 255},
	}

	for _, row := range specTable {
		row := row
		t.Run("k="+itoaSpec(row.k), func(t *testing.T) {
			got := CodeWordLength(row.k)
			if got != row.n {
				t.Errorf("CodeWordLength(%d) = %d; F5 paper Table 1 requires n = %d",
					row.k, got, row.n)
			}
		})
	}
}

// TestF5SpecTable1_Triples pins the (k, message_bits_per_codeword,
// coefs_per_codeword) triples from Westfeld 2001, Table 1.
//
// For the (1, n, k) code family used in F5:
//   - message_bits_per_codeword = k
//   - coefs_per_codeword = n = 2^k - 1
//
// f5matrix doesn't expose a helper that returns k itself (it's the input),
// so we cross-check CodeWordLength against both columns by deriving n from
// k and asserting it matches the paper. If f5matrix ever grows a
// MessageBitsPerCodeword(k) or CoefsPerCodeword(k) helper, extend this test
// to call them directly.
func TestF5SpecTable1_Triples(t *testing.T) {
	// Westfeld 2001, Table 1: (k, message bits, change density)
	// "change density" ≈ 1/(n+1) but we only pin the deterministic
	// structural columns here (k, bits, n).
	specTable := []struct {
		k                      int
		messageBitsPerCodeword int
		coefsPerCodeword       int
	}{
		{1, 1, 1},
		{2, 2, 3},
		{3, 3, 7},
		{4, 4, 15},
		{5, 5, 31},
		{6, 6, 63},
		{7, 7, 127},
		{8, 8, 255},
	}

	for _, row := range specTable {
		row := row
		t.Run("k="+itoaSpec(row.k), func(t *testing.T) {
			// Per F5: message_bits_per_codeword is k by construction.
			if row.messageBitsPerCodeword != row.k {
				t.Fatalf("bad spec row: messageBitsPerCodeword(%d) != k(%d)",
					row.messageBitsPerCodeword, row.k)
			}

			// coefs_per_codeword is what CodeWordLength returns.
			gotN := CodeWordLength(row.k)
			if gotN != row.coefsPerCodeword {
				t.Errorf("CodeWordLength(%d) = %d; F5 paper Table 1 requires coefs_per_codeword = %d",
					row.k, gotN, row.coefsPerCodeword)
			}
		})
	}
}

// itoaSpec is a tiny local int→string helper so this spec file has no
// strconv dependency — keeps the test's import surface minimal.
func itoaSpec(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
