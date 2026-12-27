# Lullaby (`.lly`) & LullabyWM

**Lullaby** is a fast, natively compiled programming language written in Go that transpiles to C (`clang -O2`), featuring C FFI, structs, arrays, file I/O, and an interactive REPL.

**LullabyWM** (`wm.lly`) is a lightweight master-stack X11 tiling window manager written in Lullaby.

---

## Language Features

- **Variables & Reassignment:** `let x = 10; x = x + 5;`
- **Strings & Concatenation:** `let s = "Hello " + "Lullaby!";`
- **Control Flow:** `if (...) { ... } else if (...) { ... } else { ... }`, `while (...) { ... }`, `for (let i = 0; i < 10; i = i + 1) { ... }`
- **Functions & Typed Parameters:** `fn greet(name: str, count) { ... return 0; }`
- **Structs:** `struct Box { x, y, w, h }`, `let b = Box { x: 0, y: 0, w: 800, h: 600 };`, `b.w = 1024;`
- **Arrays:** `let a = [10, 20, 30];`, `a[1] = 99;`, `len(a)`
- **Operators:** `+`, `-`, `*`, `/`, `%`, `==`, `!=`, `<`, `>`, `<=`, `>=`, `&&`, `||`, `!`
- **File I/O & Helpers:** `read_file(path)`, `write_file(path, text)`, `int_to_str(n)`, `len(str)`
- **C Interop:** `import_c "<math.h>";` and `extern fn pow(base, exp);` with linker flags forwarded to `clang`

---

## Installation

Requires Go (`>= 1.27.5`) and `clang` (or `gcc`):

```bash
git clone https://github.com/DeltabsoluteZero/lullaby.git
cd lullaby
go install ./cmd/lullaby
```

## CLI Usage

```bash
# Start interactive REPL (compiles with -O0 for fast turnaround)
lullaby repl

# Scaffold a new Lullaby file
lullaby init hello.lly

# Compile and run immediately (add --fast for -O0 compilation)
lullaby run hello.lly
lullaby run hello.lly --fast

# Build a standalone native executable (auto-detects clang, gcc, or cc)
lullaby build wm.lly -o wm -I. -lX11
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
