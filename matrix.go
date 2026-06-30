// Package f5matrix provides matrix encoding operations for F5 steganography.
// These operations are shared across f5messageextract, f5messageembed, and f5imagerecover.
package f5matrix

import (
	"errors"
	"fmt"

	"github.com/0verkilll/f5coefficient"
	"github.com/0verkilll/f5core"
)

// Matrix encoding errors
var (
	// ErrEmptyCodeWord indicates that an empty code word was provided.
	ErrEmptyCodeWord = errors.New("empty code word")

	// ErrInvalidKParameter indicates that the k parameter is out of valid range (1-8).
	ErrInvalidKParameter = errors.New("invalid k parameter: must be 1-8")

	// ErrCodeWordSizeMismatch indicates that the code word size doesn't match n = 2^k - 1.
	ErrCodeWordSizeMismatch = errors.New("code word size mismatch")

	// ErrMessageBitsExceedK indicates that message bits exceed the maximum for k bits.
	ErrMessageBitsExceedK = errors.New("message bits exceed k-bit maximum")
)

// CodeWordLength returns the code word length n for a given k parameter.
//
// In F5's (1, n, k) matrix encoding, n = 2^k - 1.
//
// Parameters:
//   - k: The encoding parameter (typically 1-8)
//
// Returns:
//   - n: The code word length
//
// Example:
//
//	CodeWordLength(1) // Returns 1
//	CodeWordLength(2) // Returns 3
//	CodeWordLength(3) // Returns 7
//	CodeWordLength(4) // Returns 15
//	CodeWordLength(8) // Returns 255
func CodeWordLength(k int) int {
	return (1 << k) - 1
}

// ComputeCodeWordHash computes the hash function for matrix encoding.
//
// The hash function is defined as: f(a) = XOR(i=1 to n) of (a_i * i)
// where a_i is the steganographic bit value at position i.
//
// This function is central to the (1, n, k) matrix encoding used in F5.
// The hash produces a k-bit value that represents the current state of
// the code word from the perspective of steganographic data.
//
// Parameters:
//   - codeWord: A slice of steganographic bit values (0 or 1), length n
//
// Returns:
//   - The k-bit hash value computed by XORing indices where a_i = 1
//
// Example:
//
//	// For k=2, n=3:
//	ComputeCodeWordHash([]int{1, 0, 1}) // Returns 1 XOR 3 = 2
//	ComputeCodeWordHash([]int{1, 1, 1}) // Returns 1 XOR 2 XOR 3 = 0
//	ComputeCodeWordHash([]int{0, 0, 0}) // Returns 0
func ComputeCodeWordHash(codeWord []int) int {
	hash := 0
	// XOR together all indices i (1-indexed) where a_i = 1
	for i := 0; i < len(codeWord); i++ {
		if codeWord[i] != 0 {
			// Position is 1-indexed in the formula, so add 1
			hash ^= i + 1
		}
	}
	return hash
}

// MatrixEncode performs (1, n, k) matrix encoding to determine which coefficient
// to modify in order to embed k message bits.
//
// F5 implements matrix encoding with d_max = 1, meaning at most one coefficient
// is changed per code word. The code word length is n = 2^k - 1.
//
// The algorithm:
//  1. Compute the hash of the current code word: h = f(a)
//  2. Calculate the position to change: s = messageBits XOR h
//  3. If s = 0, no change is needed (message already matches)
//  4. If s > 0, change the coefficient at position s (1-indexed)
//
// Parameters:
//   - codeWord: Steganographic bit values of the n coefficients (length must be 2^k - 1)
//   - messageBits: The k-bit message chunk to embed (0 to 2^k - 1)
//   - k: The encoding parameter (1-8), determines code word length n = 2^k - 1
//
// Returns:
//   - changePosition: 0 if no change needed, or 1 to n indicating which position to modify
//   - err: Error if parameters are invalid
//
// Example:
//
//	// For k=2, n=3, embedding message bits 2 into code word [1,0,0]:
//	// hash = 1, s = 2 XOR 1 = 3, so change position 3
//	pos, _ := MatrixEncode([]int{1, 0, 0}, 2, 2) // Returns 3
//
//	// If message already matches hash, no change needed:
//	pos, _ := MatrixEncode([]int{1, 0, 0}, 1, 2) // Returns 0 (hash=1, s=1 XOR 1=0)
func MatrixEncode(codeWord []int, messageBits, k int) (changePosition int, err error) {
	// Validate k parameter (1-8 supported)
	if k < f5core.MinKParameter || k > f5core.MaxKParameter {
		return 0, ErrInvalidKParameter
	}

	// Calculate expected code word length: n = 2^k - 1
	n := CodeWordLength(k)

	// Validate code word
	if len(codeWord) == 0 {
		return 0, ErrEmptyCodeWord
	}
	if len(codeWord) != n {
		return 0, fmt.Errorf("%w: expected %d, got %d", ErrCodeWordSizeMismatch, n, len(codeWord))
	}

	// Validate message bits don't exceed k-bit maximum
	maxMessageBits := CodeWordLength(k)
	if messageBits < 0 || messageBits > maxMessageBits {
		return 0, fmt.Errorf("%w: %d exceeds maximum %d for k=%d",
			ErrMessageBitsExceedK, messageBits, maxMessageBits, k)
	}

	// Compute hash of current code word: f(a)
	hash := ComputeCodeWordHash(codeWord)

	// Calculate position to change: s = messageBits XOR hash
	// If s = 0, no change needed
	// If s > 0, change coefficient at position s (1-indexed)
	changePosition = messageBits ^ hash

	return changePosition, nil
}

// DetermineChangePosition determines which coefficient position was changed during
// embedding to encode the given message bits.
//
// This is the inverse operation for recovery analysis. Given the current state of a
// code word (after embedding) and the message bits that were embedded, this function
// calculates which position was modified.
//
// The function is mathematically identical to MatrixEncode because the XOR operation
// is symmetric: if we know the result and one operand, we can find the other.
//
// Parameters:
//   - codeWord: Steganographic bit values of the n coefficients (length must be 2^k - 1)
//   - messageBits: The k-bit message chunk that was embedded (0 to 2^k - 1)
//   - k: The encoding parameter (1-8), determines code word length n = 2^k - 1
//
// Returns:
//   - changePosition: 0 if no change was made, or 1 to n indicating which position was modified
//   - err: Error if parameters are invalid
func DetermineChangePosition(codeWord []int, messageBits, k int) (changePosition int, err error) {
	return MatrixEncode(codeWord, messageBits, k)
}

// ApplyMatrixChange applies the coefficient modification at the calculated position.
//
// This function modifies the coefficient array in-place at the position determined
// by matrix encoding. Position 0 means no change is needed. Position 1 to n
// indicates which coefficient (1-indexed) should be modified.
//
// The modification follows F4/F5 rules using ModifyCoefficient.
// This may cause shrinkage if the coefficient is 1 or -1, resulting in a 0.
// The caller is responsible for detecting and handling shrinkage.
//
// Parameters:
//   - coefficients: The coefficient array to modify (modified in-place)
//   - indices: The actual indices into coefficients for each code word position
//   - position: The 1-indexed position to change (0 = no change)
//
// Returns:
//   - The new coefficient value at the modified position (0 if position is 0)
//
// Example:
//
//	coeffs := []int16{5, 3, -2}
//	indices := []int{0, 1, 2}
//	newVal := ApplyMatrixChange(coeffs, indices, 2) // Modifies coeffs[1], returns 2
func ApplyMatrixChange(coefficients []int16, indices []int, position int) int16 {
	// Position 0 means no change needed
	if position == 0 {
		return 0
	}

	// Position is 1-indexed, so position 1 corresponds to indices[0]
	idx := position - 1
	if idx < 0 || idx >= len(indices) {
		return 0
	}

	// Get the actual coefficient index
	coeffIdx := indices[idx]
	if coeffIdx < 0 || coeffIdx >= len(coefficients) {
		return 0
	}

	// Apply the modification using the F4/F5 scheme
	coefficients[coeffIdx] = f5coefficient.ModifyCoefficient(coefficients[coeffIdx])

	return coefficients[coeffIdx]
}

// ExtractStegoBits extracts the steganographic bit values from a slice of coefficients.
//
// This is a convenience wrapper around f5coefficient.ExtractStegoBits. It allocates
// a fresh []int on every call; in matrix-encoding inner loops (once per codeword,
// thousands of codewords per JPEG) those allocations add up. For allocation-
// sensitive callers, prefer [ExtractStegoBitsInto], which writes into a caller-
// supplied scratch slice and allocates only when the scratch capacity is
// insufficient.
//
// Parameters:
//   - coefficients: The coefficient values
//
// Returns:
//   - A slice of steganographic bits (0 or 1) for each coefficient
func ExtractStegoBits(coefficients []int16) []int {
	return f5coefficient.ExtractStegoBits(coefficients)
}

// ExtractStegoBitsInto is the zero-allocation variant of ExtractStegoBits.
// It writes one stego bit per coefficient into dst[:len(coefficients)].
// Caller must supply a slice with cap >= len(coefficients); the returned
// slice shares the backing array. Use this in matrix-encoding inner loops
// where allocating on every codeword is expensive.
func ExtractStegoBitsInto(dst []int, coefficients []int16) []int {
	return f5coefficient.ExtractStegoBitsInto(dst, coefficients)
}
