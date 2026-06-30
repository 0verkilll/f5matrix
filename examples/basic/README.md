# Basic Example

This example demonstrates the (1, n, k) matrix encoding operations in the `f5matrix` package.

## What It Shows

1. **Code Word Lengths** - Relationship between k parameter and code word size (n = 2^k - 1)
2. **ComputeCodeWordHash** - The XOR-based hash function for matrix encoding
3. **MatrixEncode** - Finding which coefficient to change to embed message bits
4. **Complete Embedding Simulation** - Full workflow with coefficient modification
5. **Error Handling** - Proper handling of invalid inputs
6. **All Embeddings Table** - Exhaustive table for k=2 showing all combinations

## Running

```bash
go run main.go
```

## Expected Output

```
=== F5 Matrix Encoding Examples ===

1. Code Word Lengths (n = 2^k - 1):
   k=1: n=  1 coefficients (1.00 bits/coeff avg)
   k=2: n=  3 coefficients (0.67 bits/coeff avg)
   k=3: n=  7 coefficients (0.43 bits/coeff avg)
   k=4: n= 15 coefficients (0.27 bits/coeff avg)
   k=5: n= 31 coefficients (0.16 bits/coeff avg)
   k=6: n= 63 coefficients (0.10 bits/coeff avg)
   k=7: n=127 coefficients (0.06 bits/coeff avg)
   k=8: n=255 coefficients (0.03 bits/coeff avg)

2. ComputeCodeWordHash Examples:
   CodeWord [0 0 0] -> hash = 0
   CodeWord [1 0 0] -> hash = 1
   CodeWord [0 1 0] -> hash = 2
   CodeWord [0 0 1] -> hash = 3
   CodeWord [1 1 0] -> hash = 3
   CodeWord [1 0 1] -> hash = 2
   CodeWord [1 1 1] -> hash = 0

3. MatrixEncode (k=2, n=3):
   Current code word: [1 0 0] (hash = 1)
   Embed 0: Change position 1
   Embed 1: No change needed
   Embed 2: Change position 3
   Embed 3: Change position 2

4. Complete Embedding Simulation (k=3, n=7):
   Original coefficients: [5 -3 2 -4 7 -1 3]
   Code word (stego bits): [1 0 0 1 1 0 1]
   Current hash: 5
   Message bits to embed: 5
   Change position: 0
   Verification - extracted bits: 5 (expected: 5) ✓

5. Error Handling:
   k=0: invalid k parameter: must be 1-8
   Wrong size: code word size mismatch: expected 3, got 2
   Bits exceed max: message bits exceed k-bit maximum: 10 exceeds maximum 3 for k=2

6. All Embeddings for k=2 (n=3):
   CodeWord | Hash | Target | Position
   ---------+------+--------+---------
   [0 0 0]  |  0   |   0    |    0
   [0 0 0]  |  0   |   1    |    1
   ...
```

## Key Concepts

### Matrix Encoding (1, n, k)

F5 uses (1, n, k) matrix encoding where:
- **1**: At most 1 coefficient is changed per code word
- **n**: Code word length = 2^k - 1 coefficients
- **k**: Number of message bits embedded per code word

### Hash Function

The hash function f(a) computes the current "state" of a code word:

```
f(a) = XOR of all (i) where a[i-1] = 1
```

For a code word `[1, 0, 1]`:
- Position 1 has bit 1: include 1
- Position 2 has bit 0: skip
- Position 3 has bit 1: include 3
- Hash = 1 XOR 3 = 2

### Encoding Process

To embed message bits `m` into a code word:

1. Compute current hash: `h = f(codeWord)`
2. Find change position: `s = m XOR h`
3. If `s = 0`: no change needed (message already matches)
4. If `s > 0`: change coefficient at position `s`

### Efficiency

Higher k values embed more bits per change but require more coefficients:

| k | n | Bits/Change | Efficiency |
|---|---|-------------|------------|
| 1 | 1 | 1 | 1.00 |
| 2 | 3 | 2 | 0.67 |
| 3 | 7 | 3 | 0.43 |
| 4 | 15 | 4 | 0.27 |

The optimal k depends on the image's embedding capacity.
