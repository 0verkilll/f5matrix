package f5matrix

import (
	"testing"
)

func FuzzCodeWordLength(f *testing.F) {
	// Add seed corpus for valid k values only
	f.Add(1)
	f.Add(2)
	f.Add(4)
	f.Add(8)

	f.Fuzz(func(t *testing.T, k int) {
		// Skip invalid k values (negative or too large would cause issues)
		if k < 0 || k > 30 {
			return
		}

		result := CodeWordLength(k)

		// For valid k (positive), result should be positive
		if k > 0 {
			if result <= 0 {
				t.Errorf("CodeWordLength(%d) = %d, want positive", k, result)
			}
		}

		// Verify formula: n = 2^k - 1
		expected := (1 << k) - 1
		if result != expected {
			t.Errorf("CodeWordLength(%d) = %d, want %d", k, result, expected)
		}
	})
}

func FuzzComputeCodeWordHash(f *testing.F) {
	// Add seed corpus with various code words
	f.Add([]byte{0, 0, 0})
	f.Add([]byte{1, 0, 0})
	f.Add([]byte{1, 1, 1})
	f.Add([]byte{0, 1, 0})
	f.Add([]byte{1, 0, 1, 0, 1, 0, 1})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}

		// Convert bytes to code word (0 or 1)
		codeWord := make([]int, len(data))
		for i, b := range data {
			codeWord[i] = int(b) & 1
		}

		result := ComputeCodeWordHash(codeWord)

		// Result should be non-negative
		if result < 0 {
			t.Errorf("ComputeCodeWordHash returned negative: %d", result)
		}

		// For code word of length n, result should be <= n (maximum XOR of all 1..n)
		// Actually result can be larger for long code words, but should be consistent
		result2 := ComputeCodeWordHash(codeWord)
		if result != result2 {
			t.Errorf("ComputeCodeWordHash not deterministic: %d vs %d", result, result2)
		}
	})
}

func FuzzComputeCodeWordHashToggle(f *testing.F) {
	// Test that toggling position i XORs result by (i+1)
	f.Add(3, 0)
	f.Add(7, 3)
	f.Add(15, 7)
	f.Add(255, 100)

	f.Fuzz(func(t *testing.T, size, togglePos int) {
		if size <= 0 || size > 255 {
			return
		}
		if togglePos < 0 || togglePos >= size {
			return
		}

		codeWord := make([]int, size)
		baseHash := ComputeCodeWordHash(codeWord)

		codeWord[togglePos] = 1
		newHash := ComputeCodeWordHash(codeWord)

		expected := baseHash ^ (togglePos + 1)
		if newHash != expected {
			t.Errorf("Toggle position %d: got %d, want %d (base %d)", togglePos, newHash, expected, baseHash)
		}
	})
}

func FuzzMatrixEncode(f *testing.F) {
	// Add seed corpus
	f.Add([]byte{1, 0, 0}, 2, 2)
	f.Add([]byte{0, 0, 0}, 0, 1)
	f.Add([]byte{1, 1, 1}, 0, 2)
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0}, 5, 3)

	f.Fuzz(func(t *testing.T, data []byte, messageBits, k int) {
		// Constrain k to valid range
		if k < 1 || k > 8 {
			return
		}

		n := CodeWordLength(k)

		// Need code word of exact length
		if len(data) != n {
			return
		}

		// Constrain message bits
		if messageBits < 0 || messageBits > n {
			return
		}

		// Convert to code word
		codeWord := make([]int, n)
		for i := 0; i < n; i++ {
			codeWord[i] = int(data[i]) & 1
		}

		pos, err := MatrixEncode(codeWord, messageBits, k)
		if err != nil {
			t.Errorf("MatrixEncode error: %v", err)
			return
		}

		// Position should be 0 to n
		if pos < 0 || pos > n {
			t.Errorf("MatrixEncode returned position %d, want 0-%d", pos, n)
		}

		// Verify: applying the change should make hash equal message
		modified := make([]int, n)
		copy(modified, codeWord)
		if pos > 0 {
			modified[pos-1] ^= 1
		}

		hash := ComputeCodeWordHash(modified)
		if hash != messageBits {
			t.Errorf("After encoding, hash=%d, want %d (codeWord=%v, pos=%d)",
				hash, messageBits, codeWord, pos)
		}
	})
}

func FuzzMatrixEncodeErrorCases(f *testing.F) {
	// Test error handling
	f.Add([]byte{1, 0, 0}, 2, 0)  // k too small
	f.Add([]byte{1, 0, 0}, 2, 9)  // k too large
	f.Add([]byte{1, 0}, 2, 2)     // wrong size
	f.Add([]byte{1, 0, 0}, 10, 2) // message too large

	f.Fuzz(func(t *testing.T, data []byte, messageBits, k int) {
		// Convert to code word
		codeWord := make([]int, len(data))
		for i, b := range data {
			codeWord[i] = int(b) & 1
		}

		pos, err := MatrixEncode(codeWord, messageBits, k)

		// If k is out of range, should error
		if k < 1 || k > 8 {
			if err == nil {
				t.Errorf("Expected error for k=%d", k)
			}
			return
		}

		// If code word is wrong size, should error
		n := CodeWordLength(k)
		if len(codeWord) == 0 {
			if err == nil {
				t.Error("Expected error for empty code word")
			}
			return
		}
		if len(codeWord) != n {
			if err == nil {
				t.Errorf("Expected error for wrong size: got %d, need %d", len(codeWord), n)
			}
			return
		}

		// If message is out of range, should error
		if messageBits < 0 || messageBits > n {
			if err == nil {
				t.Errorf("Expected error for messageBits=%d (max=%d)", messageBits, n)
			}
			return
		}

		// Otherwise should succeed
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if pos < 0 || pos > n {
			t.Errorf("Position out of range: %d", pos)
		}
	})
}

func FuzzApplyMatrixChange(f *testing.F) {
	// Add seed corpus
	f.Add([]byte{5, 3, 250}, []byte{0, 1, 2}, 1)
	f.Add([]byte{1, 2, 3, 4}, []byte{0, 1, 2, 3}, 2)
	f.Add([]byte{10, 20}, []byte{0, 1}, 0)

	f.Fuzz(func(t *testing.T, coeffData, indexData []byte, position int) {
		if len(coeffData) == 0 || len(indexData) == 0 {
			return
		}

		// Convert to coefficients
		coefficients := make([]int16, len(coeffData))
		for i, b := range coeffData {
			coefficients[i] = int16(b) - 128 // Range -128 to 127
		}

		// Convert to indices (ensure valid range)
		indices := make([]int, len(indexData))
		for i, b := range indexData {
			indices[i] = int(b) % len(coefficients)
		}

		// Make a copy for modification
		coeffsCopy := make([]int16, len(coefficients))
		copy(coeffsCopy, coefficients)

		result := ApplyMatrixChange(coeffsCopy, indices, position)

		// Position 0 should not change anything
		if position == 0 {
			if result != 0 {
				t.Errorf("Position 0 should return 0, got %d", result)
			}
			for i := range coeffsCopy {
				if coeffsCopy[i] != coefficients[i] {
					t.Errorf("Position 0 should not modify coefficients")
				}
			}
		}

		// Valid position should modify the correct coefficient
		if position >= 1 && position <= len(indices) {
			idx := position - 1
			coeffIdx := indices[idx]
			if coeffIdx >= 0 && coeffIdx < len(coefficients) {
				// Coefficient should have been modified
				// The modification decrements absolute value
				origAbs := coefficients[coeffIdx]
				if origAbs < 0 {
					origAbs = -origAbs
				}
				newAbs := coeffsCopy[coeffIdx]
				if newAbs < 0 {
					newAbs = -newAbs
				}
				if newAbs > origAbs {
					t.Errorf("Modified coefficient absolute value increased: %d -> %d",
						coefficients[coeffIdx], coeffsCopy[coeffIdx])
				}
			}
		}
	})
}

func FuzzExtractStegoBits(f *testing.F) {
	// Add seed corpus
	f.Add([]byte{0, 3, 128, 255})

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) < 2 {
			return
		}

		// Convert bytes to int16 coefficients
		n := len(data) / 2
		coefficients := make([]int16, n)
		for i := 0; i < n; i++ {
			coefficients[i] = int16(data[i*2]) | int16(data[i*2+1])<<8
		}

		bits := ExtractStegoBits(coefficients)

		// Should have same length
		if len(bits) != len(coefficients) {
			t.Errorf("Length mismatch: %d coefficients, %d bits", len(coefficients), len(bits))
		}

		// All bits should be 0 or 1
		for i, bit := range bits {
			if bit != 0 && bit != 1 {
				t.Errorf("Bit[%d] = %d, want 0 or 1", i, bit)
			}
		}
	})
}

func FuzzMatrixEncodeDecodeSymmetry(f *testing.F) {
	// Test that MatrixEncode and DetermineChangePosition are identical
	f.Add([]byte{1, 0, 0}, 2, 2)
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0}, 3, 3)

	f.Fuzz(func(t *testing.T, data []byte, messageBits, k int) {
		if k < 1 || k > 8 {
			return
		}

		n := CodeWordLength(k)
		if len(data) != n {
			return
		}
		if messageBits < 0 || messageBits > n {
			return
		}

		codeWord := make([]int, n)
		for i := 0; i < n; i++ {
			codeWord[i] = int(data[i]) & 1
		}

		pos1, err1 := MatrixEncode(codeWord, messageBits, k)
		pos2, err2 := DetermineChangePosition(codeWord, messageBits, k)

		if (err1 == nil) != (err2 == nil) {
			t.Errorf("Error mismatch: MatrixEncode=%v, DetermineChangePosition=%v", err1, err2)
		}
		if pos1 != pos2 {
			t.Errorf("Position mismatch: MatrixEncode=%d, DetermineChangePosition=%d", pos1, pos2)
		}
	})
}
