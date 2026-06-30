// SPDX-License-Identifier: MIT
// Copyright (C) 2026 0verkilll

//go:build integration

// Package f5matrix_test — end-to-end round-trip tests that drive the full
// embed + extract pipeline via the sibling f5messageembed and
// f5messageextract packages.
//
// This file lives in the external xtest package (f5matrix_test, not
// f5matrix) so that its imports don't pull f5messageembed /
// f5messageextract into the f5matrix package graph. Both of those packages
// depend on f5matrix, so an internal test file that imported them would
// induce a test-time import cycle even though the build graph itself is
// acyclic.
//
// The test is additionally gated behind the `integration` build tag so
// that a plain `go test ./...` in the non-workspace module graph does not
// try to resolve imports that aren't in f5matrix's go.mod. The imports
// only resolve under a workspace (go.work) that has all three trees
// checked out locally.
//
// How to run:
//
//	GOTOOLCHAIN=auto \
//	GOWORK=/path/to/f5messageextract/go.work \
//	go test -tags=integration -count=1 -race ./...
//
// Purpose: pin the matrix-encoding inner loop to its contract. Whatever
// helpers f5matrix exposes to embed/extract must round-trip through a real
// embed/extract at the same k, or the helpers are wrong regardless of how
// green the unit tests look.

package f5matrix_test

import (
	"bytes"
	"testing"

	"github.com/0verkilll/f5messageembed"
	f5extract "github.com/0verkilll/f5messageextract"
	"github.com/0verkilll/f5prng"
	"github.com/0verkilll/fisheryates"
	"github.com/0verkilll/sha1"
)

// rtMatrixHasher adapts the sha1 package's Hasher to f5extract.Hasher.
// The extract side only needs Sum([]byte) []byte; sha1 returns an error
// (for inputs > 2^61 bytes) which can't happen in tests.
type rtMatrixHasher struct {
	inner sha1.Hasher
}

func (h *rtMatrixHasher) Sum(data []byte) []byte {
	out, err := h.inner.Sum(data)
	if err != nil {
		// Only fails for message sizes that can't occur in tests. Panic so
		// a future dep bump that breaks this invariant is loud.
		panic(err)
	}
	return out
}

// rtMatrixPermutator forwards the extract-side RandomSource (a type alias
// for f5prng.RandomSource) straight through to fisheryates. fisheryates
// exposes the same RandomSource surface via f5prng, so no wrapper shim is
// needed on the inner call.
type rtMatrixPermutator struct {
	inner fisheryates.Permutator
}

func (p *rtMatrixPermutator) Generate(size int, random f5extract.RandomSource) ([]int, error) {
	return p.inner.Generate(size, random)
}

func (p *rtMatrixPermutator) GenerateInto(buf []int, size int, random f5extract.RandomSource) ([]int, error) {
	return p.inner.GenerateInto(buf, size, random)
}

// rtBuildCoefficientsMatrix produces a coefficient slice large enough to
// survive embedding at any k in [1..8] without hitting shrinkage. DC
// positions (every 64th slot) are populated with a large magnitude so the
// embed/extract DC-skip logic has something to skip, and the remaining
// slots cycle through ±3..±10 so decrementing |coeff| never reaches zero.
func rtBuildCoefficientsMatrix(size int) []int16 {
	coeffs := make([]int16, size)
	for i := range coeffs {
		if i%64 == 0 {
			coeffs[i] = 100
			continue
		}
		switch i % 8 {
		case 0:
			coeffs[i] = 5
		case 1:
			coeffs[i] = -4
		case 2:
			coeffs[i] = 3
		case 3:
			coeffs[i] = -6
		case 4:
			coeffs[i] = 7
		case 5:
			coeffs[i] = -3
		case 6:
			coeffs[i] = 8
		case 7:
			coeffs[i] = -10
		}
	}
	return coeffs
}

// itoaRT is a minimal int→string helper for subtest names.
func itoaRT(n int) string {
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

// TestRoundTrip_Matrix_EmbedExtract drives f5messageembed.Embed +
// f5messageextract.Extract with matched hasher / permutator / PRNG factory
// components at k ∈ {2, 4, 6}. These three k values exercise distinct
// branches of the matrix-encoding path:
//
//	k=2: n=3   — smallest non-trivial codeword (tight XOR path)
//	k=4: n=15  — mid-range codeword (typical runtime hot path)
//	k=6: n=63  — larger codeword (nontrivial bit-packing per chunk)
//
// For each k we embed a short message with a fixed password, then extract
// with the same password and assert the round-tripped bytes match. A
// mismatch here means f5matrix's matrix encoding helpers are diverging
// from the embed/extract expectations, even if the unit tests pass.
func TestRoundTrip_Matrix_EmbedExtract(t *testing.T) {
	const bufSize = 16 * 1024 // 16 KiB of int16 coefficients per spec
	password := "matrix-roundtrip-pw"
	message := []byte("hi from f5matrix")

	kValues := []int{2, 4, 6}

	for _, k := range kValues {
		k := k
		t.Run("k="+itoaRT(k), func(t *testing.T) {
			coeffs := rtBuildCoefficientsMatrix(bufSize)

			// --- Embed side
			embedResult, err := f5messageembed.EmbedWithOptions(
				coeffs,
				password,
				message,
				f5messageembed.EmbedOptions{ForceK: k},
			)
			if err != nil {
				t.Fatalf("embed failed at k=%d: %v", k, err)
			}
			if embedResult.KParameter != k {
				t.Fatalf("embed: KParameter=%d, want %d", embedResult.KParameter, k)
			}
			if embedResult.BytesEmbedded != len(message) {
				t.Fatalf("embed: BytesEmbedded=%d, want %d",
					embedResult.BytesEmbedded, len(message))
			}

			// --- Extract side — mirror the embed pipeline: real SHA-1 +
			// fisher-yates + f5prng DefaultFactory so the two sides shuffle
			// identically.
			hasher := &rtMatrixHasher{inner: sha1.NewSHA1(sha1.NewBigEndian())}
			permutator := &rtMatrixPermutator{inner: fisheryates.NewFisherYates()}
			extractor := f5extract.NewExtractor(
				hasher,
				permutator,
				f5extract.WithPRNGFactory(f5prng.NewDefaultFactory()),
			)

			extracted, err := extractor.Extract(coeffs, password)
			if err != nil {
				t.Fatalf("extract failed at k=%d: %v", k, err)
			}
			if extracted.K != k {
				t.Errorf("extract: K=%d, want %d", extracted.K, k)
			}
			if extracted.FileSize != len(message) {
				t.Errorf("extract: FileSize=%d, want %d",
					extracted.FileSize, len(message))
			}
			if !bytes.Equal(extracted.Data, message) {
				t.Errorf("round-trip mismatch at k=%d:\n  got:  %q\n  want: %q",
					k, extracted.Data, message)
			}
		})
	}
}
