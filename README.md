# Lullaby (`.lly`) & LullabyWM

**Lullaby** is a fast, natively compiled programming language written in Go that transpiles to C (`clang -O2`), featuring C FFI, structs, arrays, file I/O, and an interactive REPL.

**LullabyWM** (`wm.lly`) is a lightweight master-stack X11 tiling window manager written in Lullaby.

---

## Language Features

- **Variables & Reassignment:** `let x = 10; x = x + 5; x += 2;` (also `-=`, `*=`, `/=`, `%=`)
- **Booleans:** `true`, `false`
- **Strings & Concatenation:** `let s = "Hello " + "Lullaby!";`
- **Control Flow:** `if (...) { ... } else if (...) { ... } else { ... }`, `while (...) { ... }`, `for (let i = 0; i < 10; i += 1) { ... }`, `break;`, `continue;`
- **Functions & Types:** `fn greet(name: str, count) -> str { ... return name; }` (return type defaults to `int` when omitted)
- **Structs:** `struct Box { x, y, w, h }`, `struct User { name: str, age: int }`, `let b = Box { x: 0, y: 0, w: 800, h: 600 };`, `b.w = 1024;`
- **Arrays:** `let a = [10, 20, 30];`, `a[1] = 99;`, `len(a)`
- **Output:** `print a;` and multi-arg `print a, b;` (space-separated, newline-terminated)
- **Operators:** `+`, `-`, `*`, `/`, `%`, `+=`, `-=`, `*=`, `/=`, `%=`, `==`, `!=`, `<`, `>`, `<=`, `>=`, `&&`, `||`, `!`
- **File I/O & Helpers:** `read_file(path)`, `write_file(path, text)`, `int_to_str(n)`, `len(str)` — backed by a lightweight chained arena allocator (`ly_arena`) that is automatically freed at exit (`atexit`) for fast, leak-free allocations
- **C Interop:** `import_c "<math.h>";` and `extern fn pow(base, exp);` with linker flags forwarded to the C compiler

---

## Installation

Requires Go (`>= 1.27.5`) and `clang`, `gcc`, or `tcc` (optional, for ultra-fast `--fast` and REPL compiles):

```bash
git clone https://github.com/DeltabsoluteZero/lullaby.git
cd lullaby
go install ./cmd/lullaby
```

## CLI Usage

```bash
# Start interactive REPL (prefers tcc if installed, otherwise -O0)
lullaby repl

# Scaffold a new Lullaby file
lullaby init hello.lly

# Print generated C code to stdout (no C compiler required)
lullaby emit-c hello.lly

# Compile and run (default -O2; --fast prefers tcc / -O0; --release uses -O3 -march=native)
lullaby run hello.lly
lullaby run hello.lly --fast
lullaby run hello.lly --release

# Build a standalone native executable (auto-detects clang, gcc, or cc; prefers tcc with --fast)
lullaby build wm.lly -o wm -I. -lX11
lullaby build app.lly --release -o app
```

---

## Benchmarks

The `benchmarks/` directory compares Lullaby (`--release` and `--fast`) against Rust (`rustc -O`) on compile time and runtime for Fibonacci (`fib`), a 100M-iteration sum loop (`loop_sum`), and repeated string concatenation (`str_concat`, exercising `ly_arena`). See [`benchmarks/README.md`](benchmarks/README.md) or run:

```bash
sh benchmarks/run_bench.sh
```

---

## LullabyWM v3 Keybindings

Configure gaps and master split ratio in `lullabywm.conf` (`gap=10`, `ratio=60`).

| Shortcut | Action |
| :--- | :--- |
| `Alt + Enter` | Spawn terminal (`aterm`) |
| `Alt + Q` | Close focused window |
| `Alt + J` / `Alt + K` | Cycle focus across visible windows |
| `Alt + Space` | Swap focused window into master pane |
| `Alt + H` / `Alt + L` | Shrink / expand master split width (`25%`–`80%`) |
| `Alt + 1..4` | Switch to workspace 1–4 |
| `Alt + Shift + 1..4` | Move focused window to workspace 1–4 |
