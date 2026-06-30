# Examples

This directory contains examples demonstrating how to use the `f5matrix` package.

## Available Examples

| Example | Description |
|---------|-------------|
| [basic](./basic/) | Matrix encoding operations including hash computation, encoding, and complete embedding simulation |

## Running Examples

Each example can be run directly with `go run`:

```bash
cd examples/basic
go run main.go
```

Or run from the repository root:

```bash
go run ./examples/basic
```

## Example Output

Running the basic example produces output like:

```
=== F5 Matrix Encoding Examples ===

1. Code Word Lengths (n = 2^k - 1):
   k=1: n=  1 coefficients (1.00 bits/coeff avg)
   k=2: n=  3 coefficients (0.67 bits/coeff avg)
   k=3: n=  7 coefficients (0.43 bits/coeff avg)
   ...

2. ComputeCodeWordHash Examples:
   CodeWord [0 0 0] -> hash = 0
   CodeWord [1 0 0] -> hash = 1
   ...

3. MatrixEncode (k=2, n=3):
   Current code word: [1 0 0] (hash = 1)
   Embed 0: Change position 1
   Embed 1: No change needed
   ...
```

## Creating New Examples

When adding new examples:

1. Create a new directory under `examples/`
2. Add a `main.go` file with a `main` function
3. Add a `go.mod` file with appropriate dependencies
4. Add a `README.md` describing the example
5. Update this README to include the new example in the table
