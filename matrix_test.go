package f5matrix

import (
	"errors"
	"testing"
)

func TestCodeWordLength(t *testing.T) {
	tests := []struct {
		name string
		k    int
		want int
	}{
		{"k=1", 1, 1},
		{"k=2", 2, 3},
		{"k=3", 3, 7},
		{"k=4", 4, 15},
		{"k=5", 5, 31},
		{"k=6", 6, 63},
		{"k=7", 7, 127},
		{"k=8", 8, 255},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CodeWordLength(tt.k)
			if got != tt.want {
				t.Errorf("CodeWordLength(%d) = %d, want %d", tt.k, got, tt.want)
			}
		})
	}
}

func TestCodeWordLengthFormula(t *testing.T) {
	// Verify n = 2^k - 1
	for k := 1; k <= 8; k++ {
		expected := (1 << k) - 1
		got := CodeWordLength(k)
		if got != expected {
			t.Errorf("CodeWordLength(%d) = %d, want 2^%d - 1 = %d", k, got, k, expected)
		}
	}
}

func TestComputeCodeWordHash(t *testing.T) {
	tests := []struct {
		name     string
		codeWord []int
		want     int
	}{
		// Empty code word
		{"empty", []int{}, 0},

		// Single element
		{"single 0", []int{0}, 0},
		{"single 1", []int{1}, 1}, // 1 * 1 = 1

		// k=2, n=3 examples from documentation
		{"[1,0,1]", []int{1, 0, 1}, 2}, // 1 XOR 3 = 2
		{"[1,1,1]", []int{1, 1, 1}, 0}, // 1 XOR 2 XOR 3 = 0
		{"[0,0,0]", []int{0, 0, 0}, 0},
		{"[1,0,0]", []int{1, 0, 0}, 1}, // 1
		{"[0,1,0]", []int{0, 1, 0}, 2}, // 2
		{"[0,0,1]", []int{0, 0, 1}, 3}, // 3
		{"[1,1,0]", []int{1, 1, 0}, 3}, // 1 XOR 2 = 3
		{"[0,1,1]", []int{0, 1, 1}, 1}, // 2 XOR 3 = 1

		// k=3, n=7
		{"k3 all ones", []int{1, 1, 1, 1, 1, 1, 1}, 0}, // XOR of 1,2,3,4,5,6,7 = 0
		{"k3 first", []int{1, 0, 0, 0, 0, 0, 0}, 1},
		{"k3 last", []int{0, 0, 0, 0, 0, 0, 1}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeCodeWordHash(tt.codeWord)
			if got != tt.want {
				t.Errorf("ComputeCodeWordHash(%v) = %d, want %d", tt.codeWord, got, tt.want)
			}
		})
	}
}

func TestComputeCodeWordHashXORProperty(t *testing.T) {
	// Verify XOR property: toggling position i should XOR result by i
	codeWord := make([]int, 7)
	baseHash := ComputeCodeWordHash(codeWord) // All zeros = 0

	for i := 0; i < 7; i++ {
		codeWord[i] = 1
		hash := ComputeCodeWordHash(codeWord)
		expected := baseHash ^ (i + 1)
		if hash != expected {
			t.Errorf("Setting position %d: got %d, want %d", i, hash, expected)
		}
		codeWord[i] = 0 // Reset
	}
}

func TestMatrixEncode(t *testing.T) {
	tests := []struct { //nolint:govet // fieldalignment: test struct organized for readability
		name         string
		codeWord     []int
		wantErr      error
		wantPosition int
		messageBits  int
		k            int
	}{
		// Valid cases from documentation
		{"embed 2 into [1,0,0] k=2", []int{1, 0, 0}, nil, 3, 2, 2}, // hash=1, s=2 XOR 1=3
		{"embed 1 into [1,0,0] k=2", []int{1, 0, 0}, nil, 0, 1, 2}, // hash=1, s=1 XOR 1=0 (no change)

		// k=1, n=1
		{"k=1 embed 0", []int{0}, nil, 0, 0, 1},        // hash=0, s=0 XOR 0=0
		{"k=1 embed 1", []int{0}, nil, 1, 1, 1},        // hash=0, s=1 XOR 0=1
		{"k=1 embed 0 into 1", []int{1}, nil, 1, 0, 1}, // hash=1, s=0 XOR 1=1
		{"k=1 embed 1 into 1", []int{1}, nil, 0, 1, 1}, // hash=1, s=1 XOR 1=0

		// k=3, n=7
		{"k=3 all zeros embed 0", make([]int, 7), nil, 0, 0, 3},
		{"k=3 all zeros embed 7", make([]int, 7), nil, 7, 7, 3},

		// Error cases
		{"k=0 invalid", []int{1, 0, 0}, ErrInvalidKParameter, 0, 2, 0},
		{"k=9 invalid", []int{1, 0, 0}, ErrInvalidKParameter, 0, 2, 9},
		{"empty code word", []int{}, ErrEmptyCodeWord, 0, 0, 1},
		{"wrong size", []int{1, 0}, ErrCodeWordSizeMismatch, 0, 2, 2},         // k=2 needs n=3
		{"message too large", []int{1, 0, 0}, ErrMessageBitsExceedK, 0, 4, 2}, // max for k=2 is 3
		{"negative message", []int{1, 0, 0}, ErrMessageBitsExceedK, 0, -1, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotPos, err := MatrixEncode(tt.codeWord, tt.messageBits, tt.k)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("MatrixEncode() expected error %v, got nil", tt.wantErr)
					return
				}
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("MatrixEncode() error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("MatrixEncode() unexpected error: %v", err)
				return
			}

			if gotPos != tt.wantPosition {
				t.Errorf("MatrixEncode() position = %d, want %d", gotPos, tt.wantPosition)
			}
		})
	}
}

func TestMatrixEncodePositionRange(t *testing.T) {
	// For any valid input, position should be 0 to n
	for k := 1; k <= 8; k++ {
		n := CodeWordLength(k)
		codeWord := make([]int, n)

		for msg := 0; msg <= n; msg++ {
			pos, err := MatrixEncode(codeWord, msg, k)
			if err != nil {
				t.Errorf("k=%d, msg=%d: unexpected error %v", k, msg, err)
				continue
			}
			if pos < 0 || pos > n {
				t.Errorf("k=%d, msg=%d: position %d out of range [0, %d]", k, msg, pos, n)
			}
		}
	}
}

func TestDetermineChangePosition(t *testing.T) {
	// DetermineChangePosition should be identical to MatrixEncode
	testCases := []struct {
		codeWord    []int
		messageBits int
		k           int
	}{
		{[]int{1, 0, 0}, 2, 2},
		{[]int{1, 0, 0}, 1, 2},
		{make([]int, 7), 5, 3},
		{[]int{1}, 0, 1},
	}

	for _, tc := range testCases {
		pos1, err1 := MatrixEncode(tc.codeWord, tc.messageBits, tc.k)
		pos2, err2 := DetermineChangePosition(tc.codeWord, tc.messageBits, tc.k)

		if (err1 == nil) != (err2 == nil) {
			t.Errorf("Error mismatch for codeWord=%v, msg=%d, k=%d", tc.codeWord, tc.messageBits, tc.k)
		}
		if pos1 != pos2 {
			t.Errorf("Position mismatch for codeWord=%v, msg=%d, k=%d: MatrixEncode=%d, DetermineChangePosition=%d",
				tc.codeWord, tc.messageBits, tc.k, pos1, pos2)
		}
	}
}

func TestApplyMatrixChange(t *testing.T) {
	tests := []struct {
		name         string
		coefficients []int16
		indices      []int
		wantCoeffs   []int16
		position     int
		wantNewVal   int16
	}{
		// Position 0 = no change
		{"no change", []int16{5, 3, -2}, []int{0, 1, 2}, []int16{5, 3, -2}, 0, 0},

		// Position 1 (index 0)
		{"change pos 1 positive", []int16{5, 3, -2}, []int{0, 1, 2}, []int16{4, 3, -2}, 1, 4},

		// Position 2 (index 1)
		{"change pos 2 positive", []int16{5, 3, -2}, []int{0, 1, 2}, []int16{5, 2, -2}, 2, 2},

		// Position 3 (index 2)
		{"change pos 3 negative", []int16{5, 3, -2}, []int{0, 1, 2}, []int16{5, 3, -1}, 3, -1},

		// Shrinkage case
		{"shrinkage positive", []int16{1, 3, 5}, []int{0, 1, 2}, []int16{0, 3, 5}, 1, 0},
		{"shrinkage negative", []int16{-1, 3, 5}, []int{0, 1, 2}, []int16{0, 3, 5}, 1, 0},

		// Non-sequential indices
		{"non-sequential indices", []int16{1, 2, 3, 4, 5}, []int{4, 2, 0}, []int16{1, 2, 2, 4, 5}, 2, 2},

		// Out of bounds position (returns 0, no change)
		{"position too large", []int16{5, 3}, []int{0, 1}, []int16{5, 3}, 5, 0},

		// Empty indices
		{"empty indices", []int16{5}, []int{}, []int16{5}, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to modify
			coeffs := make([]int16, len(tt.coefficients))
			copy(coeffs, tt.coefficients)

			newVal := ApplyMatrixChange(coeffs, tt.indices, tt.position)

			if newVal != tt.wantNewVal {
				t.Errorf("ApplyMatrixChange() returned %d, want %d", newVal, tt.wantNewVal)
			}

			for i, want := range tt.wantCoeffs {
				if coeffs[i] != want {
					t.Errorf("coefficients[%d] = %d, want %d", i, coeffs[i], want)
				}
			}
		})
	}
}

func TestApplyMatrixChangeInvalidIndex(t *testing.T) {
	coeffs := []int16{5, 3, -2}

	// Index out of coefficients range
	result := ApplyMatrixChange(coeffs, []int{0, 1, 10}, 3)
	if result != 0 {
		t.Errorf("Expected 0 for out-of-bounds coefficient index, got %d", result)
	}

	// Negative index
	result = ApplyMatrixChange(coeffs, []int{0, -1, 2}, 2)
	if result != 0 {
		t.Errorf("Expected 0 for negative index, got %d", result)
	}
}

func TestExtractStegoBits(t *testing.T) {
	tests := []struct {
		name         string
		coefficients []int16
		want         []int
	}{
		{"empty", []int16{}, []int{}},
		{"positive odd", []int16{1, 3, 5}, []int{1, 1, 1}},
		{"positive even", []int16{2, 4, 6}, []int{0, 0, 0}},
		{"negative odd", []int16{-1, -3, -5}, []int{0, 0, 0}},
		{"negative even", []int16{-2, -4, -6}, []int{1, 1, 1}},
		{"mixed", []int16{1, -2, 3, -4}, []int{1, 1, 1, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExtractStegoBits(tt.coefficients)
			if len(got) != len(tt.want) {
				t.Errorf("ExtractStegoBits() length = %d, want %d", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("ExtractStegoBits()[%d] = %d, want %d", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// TestExtractStegoBitsInto_MatchesExtractStegoBits verifies that the
// zero-allocation variant produces identical output to the allocating
// variant across the same inputs. We cover the three buffer states that
// matter: nil, too-small (forces reallocation), and pre-grown (the steady
// state for pooled callers).
func TestExtractStegoBitsInto_MatchesExtractStegoBits(t *testing.T) {
	tests := []struct {
		name         string
		coefficients []int16
	}{
		{"empty", []int16{}},
		{"positive odd", []int16{1, 3, 5}},
		{"positive even", []int16{2, 4, 6}},
		{"negative odd", []int16{-1, -3, -5}},
		{"negative even", []int16{-2, -4, -6}},
		{"mixed", []int16{1, -2, 3, -4}},
		{"k=8 window", func() []int16 {
			coeffs := make([]int16, 255)
			for i := range coeffs {
				// Alternate sign and magnitude to exercise every branch of GetStegoBit.
				if i%2 == 0 {
					coeffs[i] = int16(i + 1)
				} else {
					coeffs[i] = -int16(i + 1)
				}
			}
			return coeffs
		}()},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			want := ExtractStegoBits(tt.coefficients)

			// nil dst — forces allocation inside ExtractStegoBitsInto.
			gotNil := ExtractStegoBitsInto(nil, tt.coefficients)
			if !intSliceEqual(gotNil, want) {
				t.Errorf("ExtractStegoBitsInto(nil, ...) = %v, want %v", gotNil, want)
			}

			// Too-small dst — forces reallocation.
			small := make([]int, 0, 1)
			gotSmall := ExtractStegoBitsInto(small, tt.coefficients)
			if !intSliceEqual(gotSmall, want) {
				t.Errorf("ExtractStegoBitsInto(small, ...) = %v, want %v", gotSmall, want)
			}

			// Pre-grown dst — the steady-state pooled path.
			big := make([]int, 0, len(tt.coefficients)+16)
			gotBig := ExtractStegoBitsInto(big, tt.coefficients)
			if !intSliceEqual(gotBig, want) {
				t.Errorf("ExtractStegoBitsInto(big, ...) = %v, want %v", gotBig, want)
			}
			// Sanity: when cap is sufficient, the returned slice must share
			// the backing array (the whole point of the "Into" variant).
			if cap(big) >= len(tt.coefficients) && len(tt.coefficients) > 0 {
				if cap(gotBig) != cap(big) {
					t.Errorf("ExtractStegoBitsInto: expected reuse of pre-grown backing array (cap in=%d, cap out=%d)",
						cap(big), cap(gotBig))
				}
			}
		})
	}
}

func intSliceEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestMatrixEncodeRoundtrip(t *testing.T) {
	// Test that encoding a message and then decoding extracts the same message
	for k := 1; k <= 4; k++ {
		n := CodeWordLength(k)

		for msg := 0; msg <= n; msg++ {
			// Start with all zeros code word
			codeWord := make([]int, n)

			// Encode the message
			pos, err := MatrixEncode(codeWord, msg, k)
			if err != nil {
				t.Errorf("k=%d, msg=%d: encode error %v", k, msg, err)
				continue
			}

			// Apply the change
			if pos > 0 {
				codeWord[pos-1] ^= 1 // Toggle the bit
			}

			// Verify hash now equals message
			hash := ComputeCodeWordHash(codeWord)
			if hash != msg {
				t.Errorf("k=%d, msg=%d: after encoding, hash=%d, want %d", k, msg, hash, msg)
			}
		}
	}
}

func TestMatrixEncodeAllCombinations(t *testing.T) {
	// For k=2, n=3, test all 8 code words with all 4 messages
	k := 2
	n := CodeWordLength(k)

	for bits := 0; bits < (1 << n); bits++ {
		codeWord := make([]int, n)
		for i := 0; i < n; i++ {
			if bits&(1<<i) != 0 {
				codeWord[i] = 1
			}
		}

		for msg := 0; msg <= n; msg++ {
			pos, err := MatrixEncode(codeWord, msg, k)
			if err != nil {
				t.Errorf("Unexpected error for codeWord=%v, msg=%d: %v", codeWord, msg, err)
				continue
			}

			// Make a copy and apply change
			modified := make([]int, n)
			copy(modified, codeWord)
			if pos > 0 {
				modified[pos-1] ^= 1
			}

			// Verify hash matches message
			hash := ComputeCodeWordHash(modified)
			if hash != msg {
				t.Errorf("codeWord=%v, msg=%d, pos=%d: after change hash=%d",
					codeWord, msg, pos, hash)
			}
		}
	}
}

func TestErrorConstants(t *testing.T) {
	// Verify error variables are properly initialized
	errList := []error{
		ErrEmptyCodeWord,
		ErrInvalidKParameter,
		ErrCodeWordSizeMismatch,
		ErrMessageBitsExceedK,
	}

	for _, err := range errList {
		if err == nil {
			t.Error("Error constant is nil")
			continue
		}
		if err.Error() == "" {
			t.Error("Error message is empty")
		}
	}
}

func BenchmarkCodeWordLength(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CodeWordLength((i % 8) + 1)
	}
}

func BenchmarkComputeCodeWordHash(b *testing.B) {
	codeWord := make([]int, 255)
	for i := 0; i < len(codeWord); i += 3 {
		codeWord[i] = 1
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ComputeCodeWordHash(codeWord)
	}
}

func BenchmarkMatrixEncode(b *testing.B) {
	codeWord := make([]int, 7)
	for i := 0; i < 7; i++ {
		codeWord[i] = i % 2
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := MatrixEncode(codeWord, i%8, 3); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkApplyMatrixChange(b *testing.B) {
	coefficients := make([]int16, 100)
	indices := make([]int, 7)
	for i := range coefficients {
		coefficients[i] = int16(i + 1)
	}
	for i := range indices {
		indices[i] = i * 10
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		coeffsCopy := make([]int16, len(coefficients))
		copy(coeffsCopy, coefficients)
		ApplyMatrixChange(coeffsCopy, indices, (i%7)+1)
	}
}

// BenchmarkExtractStegoBits_vs_Into contrasts the allocating
// ExtractStegoBits entry point against the zero-allocation
// ExtractStegoBitsInto variant on a codeword-sized (n = 255, k=8) window —
// the largest per-call workload in the F5 matrix-encoding inner loop.
//
// Run with:
//
//	go test -bench=BenchmarkExtractStegoBits_vs_Into -benchmem ./...
//
// Expected shape: the allocating variant reports ~255*sizeof(int) bytes
// and 1 alloc/op; the Into variant reports 0 B/op and 0 allocs/op because
// the scratch buffer is reused across iterations. This delta multiplied by
// the number of codewords per JPEG (~thousands) is the per-image savings.
func BenchmarkExtractStegoBits_vs_Into(b *testing.B) {
	// Codeword-sized window for k=8: n = 2^8 - 1 = 255. Populated with a
	// mix of signs and magnitudes so every branch in GetStegoBit fires.
	const n = 255
	coeffs := make([]int16, n)
	for i := range coeffs {
		switch i % 4 {
		case 0:
			coeffs[i] = int16(i + 1) // positive odd/even
		case 1:
			coeffs[i] = -int16(i + 1) // negative
		case 2:
			coeffs[i] = int16(-(i + 2))
		case 3:
			coeffs[i] = int16(i + 3)
		}
	}

	b.Run("ExtractStegoBits_allocating", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			bits := ExtractStegoBits(coeffs)
			// Prevent the compiler from eliding the call.
			if len(bits) != n {
				b.Fatalf("unexpected bits length: %d", len(bits))
			}
		}
	})

	b.Run("ExtractStegoBitsInto_reusebuf", func(b *testing.B) {
		// Pre-grown scratch buffer — the steady-state pooled path.
		scratch := make([]int, 0, n)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			scratch = ExtractStegoBitsInto(scratch, coeffs)
			if len(scratch) != n {
				b.Fatalf("unexpected bits length: %d", len(scratch))
			}
		}
	})
}
