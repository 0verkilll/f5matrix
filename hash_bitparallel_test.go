// SPDX-License-Identifier: MIT
// Copyright (C) 2026 0verkilll

package f5matrix

import (
	"math/rand"
	"testing"
)

// TestPackedHashMatchesUnpacked verifies that ComputeCodeWordHashPacked
// produces the same value as the canonical ComputeCodeWordHash for every
// k ∈ [1, 8] across a large random sample of codewords. Identical output
// is the load-bearing contract — if this test ever fails the bit-parallel
// path has diverged from the F5 wire format and embed/extract roundtrips
// will silently corrupt.
func TestPackedHashMatchesUnpacked(t *testing.T) {
	t.Parallel()

	const samplesPerK = 200
	rng := rand.New(rand.NewSource(0x2026F5))

	for k := 1; k <= 8; k++ {
		n := (1 << uint(k)) - 1
		for s := 0; s < samplesPerK; s++ {
			cw := make([]int, n)
			for i := range cw {
				cw[i] = int(rng.Intn(2))
			}
			classic := ComputeCodeWordHash(cw)

			packed := PackCodeWord(nil, cw)
			fast := ComputeCodeWordHashPacked(packed, k)

			if classic != fast {
				t.Fatalf("k=%d sample=%d: classic=%d packed=%d codeWord=%v",
					k, s, classic, fast, cw)
			}
		}
	}
}

// TestPackedHashEmpty: all-zero codeword always hashes to 0 regardless of
// k. Edge case but a common one (groups where every coef has even-LSB and
// the message bit is 0 produce all-zero codewords).
func TestPackedHashEmpty(t *testing.T) {
	t.Parallel()
	for k := 1; k <= 8; k++ {
		n := (1 << uint(k)) - 1
		zero := make([]uint64, (n+63)/64)
		if got := ComputeCodeWordHashPacked(zero, k); got != 0 {
			t.Fatalf("k=%d empty codeword hash = %d, want 0", k, got)
		}
	}
}

// TestPackedHashAllOnes: codeword with every bit set has hash =
// XOR(1..n). For k=2 n=3 → 1⊕2⊕3 = 0; for k=3 n=7 → 0; in general for
// n=2^k-1 the XOR is 0 iff k > 1 (XOR of 1..2^k-1 = 0 for k ≥ 1).
func TestPackedHashAllOnes(t *testing.T) {
	t.Parallel()
	for k := 1; k <= 8; k++ {
		n := (1 << uint(k)) - 1
		cw := make([]int, n)
		for i := range cw {
			cw[i] = 1
		}
		classic := ComputeCodeWordHash(cw)
		packed := PackCodeWord(nil, cw)
		fast := ComputeCodeWordHashPacked(packed, k)
		if classic != fast {
			t.Fatalf("k=%d all-ones: classic=%d packed=%d", k, classic, fast)
		}
	}
}

// TestPackedHashOutOfRangeK: invalid k returns 0 (rather than panicking).
// Validation is the caller's responsibility (MatrixEncode does it); this
// keeps the fast path branch-free.
func TestPackedHashOutOfRangeK(t *testing.T) {
	t.Parallel()
	cw := []uint64{0xDEADBEEF}
	for _, k := range []int{-1, 0, 9, 100} {
		if got := ComputeCodeWordHashPacked(cw, k); got != 0 {
			t.Errorf("k=%d expected 0, got %d", k, got)
		}
	}
}

// TestPackCodeWordReusesBuffer: PackCodeWord with a sufficiently-sized
// buffer should not reallocate (zero-allocation hot path for repeated
// calls in the embed/extract loop).
func TestPackCodeWordReusesBuffer(t *testing.T) {
	t.Parallel()
	buf := make([]uint64, 0, 16)
	bufPtr := &buf[:1][0]

	cw := make([]int, 255)
	for i := range cw {
		cw[i] = i & 1
	}
	out := PackCodeWord(buf, cw)

	if &out[:1][0] != bufPtr {
		t.Fatalf("PackCodeWord allocated new buffer instead of reusing supplied one")
	}
}

// BenchmarkComputeCodeWordHashClassic_K8 measures the branching loop
// path at k=8 (n=255), the hottest case.
func BenchmarkComputeCodeWordHashClassic_K8(b *testing.B) {
	cw := make([]int, 255)
	for i := range cw {
		cw[i] = i & 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ComputeCodeWordHash(cw)
	}
}

// BenchmarkComputeCodeWordHashPacked_K8 measures the bit-parallel path
// at k=8, with packing already done (caller's responsibility — this is
// the fast-path scenario where embed/extract pack incrementally during
// the coefficient walk).
func BenchmarkComputeCodeWordHashPacked_K8(b *testing.B) {
	cw := make([]int, 255)
	for i := range cw {
		cw[i] = i & 1
	}
	packed := PackCodeWord(nil, cw)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ComputeCodeWordHashPacked(packed, 8)
	}
}

// BenchmarkComputeCodeWordHashPackedWithPack_K8 measures the bit-parallel
// path INCLUDING the packing step (worst case — caller passes []int and
// f5matrix has to pack on every call).
func BenchmarkComputeCodeWordHashPackedWithPack_K8(b *testing.B) {
	cw := make([]int, 255)
	for i := range cw {
		cw[i] = i & 1
	}
	buf := make([]uint64, 4)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf = PackCodeWord(buf, cw)
		_ = ComputeCodeWordHashPacked(buf, 8)
	}
}
