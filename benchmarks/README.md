# Lullaby Benchmarks

Microbenchmarks comparing Lullaby (`--release` and `--fast`) against Rust (`rustc -O`) on compile time and runtime.

## Benchmarks

- **`fib`** (`fib.lly`, `fib.rs`): Recursive Fibonacci for `n = 38` (expected output: `39088169`).
- **`loop_sum`** (`loop_sum.lly`, `loop_sum.rs`): Tight 100,000,000-iteration sum loop (expected output: `4999999950000000`).
- **`str_concat`** (`str_concat.lly`, `str_concat.rs`): Concatenating `"a"` 10,000 times and printing length (expected output: `10000`). Exercises Lullaby's `ly_arena` bump allocator; note that the Rust counterpart uses amortized in-place `String::push_str` whereas Lullaby performs immutable `s = s + "a"` concatenation.

## Running

Build Lullaby first, then run the benchmark script:

```sh
go build -o lullaby ./cmd/lullaby
sh benchmarks/run_bench.sh
```

- Set `LULLABY=/path/to/lullaby` to override the binary path.
- If `tcc` (TinyCC) is installed, `lullaby --fast` automatically uses it for near-instant compiles.
- If `rustc` is not installed, Rust rows are skipped and the script exits cleanly.
