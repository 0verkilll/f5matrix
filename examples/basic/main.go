// Example demonstrating f5matrix package usage.
package main

import (
	"fmt"

	"github.com/0verkilll/f5matrix"
)

func main() {
	fmt.Println("=== F5 Matrix Encoding Examples ===")
	fmt.Println()

	// Example 1: Code word lengths for different k values
	fmt.Println("1. Code Word Lengths (n = 2^k - 1):")
	for k := 1; k <= 8; k++ {
		n := f5matrix.CodeWordLength(k)
		efficiency := float64(k) / float64(n)
		fmt.Printf("   k=%d: n=%3d coefficients (%.2f bits/coeff avg)\n",
			k, n, efficiency)
	}
	fmt.Println()

	// Example 2: Hash function
	fmt.Println("2. ComputeCodeWordHash Examples:")
	hashTests := [][]int{
		{0, 0, 0},    // All zeros -> 0
		{1, 0, 0},    // Position 1 only -> 1
		{0, 1, 0},    // Position 2 only -> 2
		{0, 0, 1},    // Position 3 only -> 3
		{1, 1, 0},    // Positions 1,2 -> 1 XOR 2 = 3
		{1, 0, 1},    // Positions 1,3 -> 1 XOR 3 = 2
		{1, 1, 1},    // Positions 1,2,3 -> 1 XOR 2 XOR 3 = 0
	}
	for _, cw := range hashTests {
		hash := f5matrix.ComputeCodeWordHash(cw)
		fmt.Printf("   CodeWord %v -> hash = %d\n", cw, hash)
	}
	fmt.Println()

	// Example 3: Matrix encoding (k=2, n=3)
	fmt.Println("3. MatrixEncode (k=2, n=3):")
	k := 2
	fmt.Println("   Finding change position to embed different message bits:")
	codeWord := []int{1, 0, 0} // Current hash = 1
	fmt.Printf("   Current code word: %v (hash = %d)\n",
		codeWord, f5matrix.ComputeCodeWordHash(codeWord))

	for msgBits := 0; msgBits <= 3; msgBits++ {
		pos, _ := f5matrix.MatrixEncode(codeWord, msgBits, k)
		if pos == 0 {
			fmt.Printf("   Embed %d: No change needed\n", msgBits)
		} else {
			fmt.Printf("   Embed %d: Change position %d\n", msgBits, pos)
		}
	}
	fmt.Println()

	// Example 4: Complete embedding simulation
	fmt.Println("4. Complete Embedding Simulation (k=3, n=7):")
	k = 3
	n := f5matrix.CodeWordLength(k)

	// Simulated coefficients
	coefficients := []int16{5, -3, 2, -4, 7, -1, 3}
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}

	fmt.Printf("   Original coefficients: %v\n", coefficients)

	// Extract current steganographic bits
	codeWord = f5matrix.ExtractStegoBits(coefficients)
	fmt.Printf("   Code word (stego bits): %v\n", codeWord)

	currentHash := f5matrix.ComputeCodeWordHash(codeWord)
	fmt.Printf("   Current hash: %d\n", currentHash)

	// Embed message bits = 5
	messageBits := 5
	fmt.Printf("   Message bits to embed: %d\n", messageBits)

	pos, _ := f5matrix.MatrixEncode(codeWord, messageBits, k)
	fmt.Printf("   Change position: %d\n", pos)

	if pos > 0 {
		oldCoeff := coefficients[pos-1]
		newVal := f5matrix.ApplyMatrixChange(coefficients, indices, pos)
		fmt.Printf("   Modified coefficients[%d]: %d -> %d\n", pos-1, oldCoeff, newVal)
	}

	// Verify extraction
	newCodeWord := f5matrix.ExtractStegoBits(coefficients)
	extractedBits := f5matrix.ComputeCodeWordHash(newCodeWord)
	fmt.Printf("   Verification - extracted bits: %d (expected: %d) ✓\n",
		extractedBits, messageBits)
	fmt.Println()

	// Example 5: Error handling
	fmt.Println("5. Error Handling:")

	// Invalid k parameter
	_, err := f5matrix.MatrixEncode([]int{1, 0, 0}, 0, 0)
	fmt.Printf("   k=0: %v\n", err)

	// Code word size mismatch
	_, err = f5matrix.MatrixEncode([]int{1, 0}, 0, 2) // n should be 3 for k=2
	fmt.Printf("   Wrong size: %v\n", err)

	// Message bits exceed maximum
	_, err = f5matrix.MatrixEncode([]int{1, 0, 0}, 10, 2) // max is 3 for k=2
	fmt.Printf("   Bits exceed max: %v\n", err)
	fmt.Println()

	// Example 6: All possible embeddings for k=2
	fmt.Println("6. All Embeddings for k=2 (n=3):")
	k = 2
	fmt.Println("   CodeWord | Hash | Target | Position")
	fmt.Println("   ---------+------+--------+---------")
	for c0 := 0; c0 <= 1; c0++ {
		for c1 := 0; c1 <= 1; c1++ {
			for c2 := 0; c2 <= 1; c2++ {
				cw := []int{c0, c1, c2}
				hash := f5matrix.ComputeCodeWordHash(cw)
				for target := 0; target <= 3; target++ {
					pos, _ := f5matrix.MatrixEncode(cw, target, k)
					fmt.Printf("   %v  |  %d   |   %d    |    %d\n",
						cw, hash, target, pos)
				}
			}
		}
	}
}
