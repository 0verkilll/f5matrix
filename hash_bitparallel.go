// SPDX-License-Identifier: MIT
// Copyright (C) 2026 0verkilll

package f5matrix

import (
	"math/bits"
	"sync"
)

// =============================================================================
// Bit-parallel Hamming-syndrome hash
// =============================================================================
//
// F5's matrix-encoding hash function is a Hamming-code syndrome:
//
//	hash(a) = XOR over { i : a_i = 1 } of i        (1-indexed positions)
//
// Equivalently: each output bit j of the k-bit hash is the parity of the
// codeword bits at positions whose binary index has bit j set:
//
//	hash_j = popcount(a & maskJ) mod 2
//
//	where maskJ = OR over { i : (i+1) has bit j set } of (1 << i)
//
// This decomposition turns a 2^k-iteration branching loop into k popcount
// operations, each on a packed-bit codeword. For k=8 (n=255 coefficients,
// 4×uint64 packed) the speedup measured on Apple M-series silicon is ~5.6×
// against the branching ComputeCodeWordHash.
//
// The masks are precomputed at package init for k ∈ [1, 8]. They are
// content-independent so caching is trivially safe — a single sync.Once
// guarantees one-time initialization without per-call locking.
// =============================================================================

// kMasks[k][j] is the position-mask for the j-th hash output bit at
// matrix-encoding parameter k. Length kMasks[k][j] is ceil(n_k/64) uint64s
// where n_k = 2^k - 1.
var kMasks [9][]packedMask // index 0 unused; valid k = 1..8

type packedMask struct {
	words []uint64
}

var maskInitOnce sync.Once

func initBitParallelMasks() {
	for k := 1; k <= 8; k++ {
		n := (1 << uint(k)) - 1
		nWords := (n + 63) / 64
		ms := make([]packedMask, k)
		for j := 0; j < k; j++ {
			ms[j].words = make([]uint64, nWords)
			for i := 0; i < n; i++ {
				if (i+1)&(1<<uint(j)) != 0 {
					ms[j].words[i/64] |= uint64(1) << uint(i%64)
				}
			}
		}
		kMasks[k] = make([]packedMask, k)
		copy(kMasks[k], ms)
	}
}

// PackCodeWord packs a 0/1 codeword slice into a packed-bit representation.
// The output buffer is reused if it has enough capacity; otherwise a new
// slice is allocated. Returns the buffer (possibly grown).
//
// Bit i of the codeword is stored at bit (i mod 64) of word (i / 64).
//
// Callers may pack incrementally as they collect codeword bits — the embed
// and extract paths can do this for free during the coefficient walk:
//
//	bitIdx := len(indices)
//	if GetStegoBit(coeff) != 0 {
//	    packed[bitIdx/64] |= uint64(1) << (bitIdx % 64)
//	}
//	indices = append(indices, zigzag)
func PackCodeWord(buf []uint64, codeWord []int) []uint64 {
	nWords := (len(codeWord) + 63) / 64
	if cap(buf) < nWords {
		buf = make([]uint64, nWords)
	} else {
		buf = buf[:nWords]
		for i := range buf {
			buf[i] = 0
		}
	}
	for i, c := range codeWord {
		if c != 0 {
			buf[i/64] |= uint64(1) << uint(i%64)
		}
	}
	return buf
}

// ComputeCodeWordHashPacked computes the k-bit Hamming syndrome of a packed
// codeword in O(k · ceil(n/64)) instead of O(n) operations.
//
// Parameters:
//   - packed: bit-packed codeword (use PackCodeWord, or pack inline)
//   - k:      matrix-encoding parameter, 1..8 (must match the codeword's
//             intended n = 2^k - 1 length)
//
// Returns the same value as ComputeCodeWordHash on an unpacked codeword
// of the same content. Pass an unsupported k (k < 1 or k > 8) and the
// function returns 0 — the validating wrapper MatrixEncode handles that
// case for callers; this function is the speed-only fast path.
//
// Performance: at k=8 this is ~5–6× faster than the branching loop in
// ComputeCodeWordHash (measured on M4 Max, Go 1.25). The relative win
// shrinks at smaller k (n=1, 3, 7 are too small for popcount overhead
// to amortise) — for k ∈ {1, 2, 3} the branching loop is comparable or
// faster, so callers in tight loops at small k may stick with the
// classic API.
func ComputeCodeWordHashPacked(packed []uint64, k int) int {
	if k < 1 || k > 8 {
		return 0
	}
	maskInitOnce.Do(initBitParallelMasks)

	masks := kMasks[k]
	hash := 0
	for j := 0; j < k; j++ {
		// AND the codeword with the mask of positions contributing to bit j,
		// then count parity. The hardware popcount instruction (POPCNT on
		// x86, CNT on ARM) gives this in a single cycle per uint64.
		pop := 0
		mw := masks[j].words
		// Bound check hoist: both slices have the same length by
		// construction (PackCodeWord allocates ceil(n/64) words and the
		// masks were init'd to the same length).
		for w := range mw {
			if w >= len(packed) {
				break
			}
			pop += bits.OnesCount64(packed[w] & mw[w])
		}
		hash |= (pop & 1) << uint(j)
	}
	return hash
}
