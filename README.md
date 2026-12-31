# Lullaby (`.lly`) & LullabyWM

**Lullaby** is a fast, natively compiled programming language written in Go that transpiles to C (`clang -O2`), featuring C FFI, structs, arrays, file I/O, and an interactive REPL.

**LullabyWM** (`wm.lly`) is a lightweight X11 window manager written in Lullaby combining **Hyprland aesthetics** (dwindle BSP tiling, inner/outer gaps, animated transitions, floating pill top bar, Catppuccin Mocha accents) with **KDE Plasma usability** (clickable `[Apps]` launcher, taskbar window buttons with titles, clickable close `[x]`, floating mode, and `Alt+Drag` move/resize).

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
lullaby build wm.lly -o wm -I. -lX11 -lXext
lullaby build app.lly --release -o app
```

---

## Benchmarks

The `benchmarks/` directory compares Lullaby (`--release` and `--fast`) against Rust (`rustc -O`) on compile time and runtime for Fibonacci (`fib`), a 100M-iteration sum loop (`loop_sum`), and repeated string concatenation (`str_concat`, exercising `ly_arena`). See [`benchmarks/README.md`](benchmarks/README.md) or run:

```bash
sh benchmarks/run_bench.sh
```

---

## LullabyWM v4 (Hyprland × KDE)

Configure gaps, layout, borders, animations, and commands in `lullabywm.conf`:

```ini
gap_in=8
gap_out=12
ratio=58
layout=0                 # 0=Dwindle (BSP), 1=Master-Stack, 2=Monocle
border_width=2
corner_radius=12         # 0=sharp corners, >0=curved corners (Alt+C toggles live)
border_active=0x89DCEB   # Catppuccin Sky
border_inactive=0x313244
anim=1                   # 1=cubic ease-out transitions, 0=instant
bar_height=34
bar_pad=6
term=aterm
launcher=rofi -show drun
```

### Keyboard & Mouse Controls

| Shortcut / Action | Description |
| :--- | :--- |
| `Alt + Enter` | Spawn terminal (`term`) |
| `Alt + D` or click `[Apps]` | Launch app menu (`launcher`) |
| `Alt + Q` or click `[x]` | Close focused window |
| `Alt + J` / `Alt + K` | Cycle focus forward / backward |
| `Alt + Space` | Swap focused tiled window into master pane |
| `Alt + T` or click `DWN`/`MST`/`MON` | Cycle layout (Dwindle BSP → Master-Stack → Monocle) |
| `Alt + C` or click `CRV`/`SHP` | Toggle curved / sharp corners live (windows + bar) |
| `Alt + F` | Toggle fullscreen (hides bar & borders) |
| `Alt + V` | Toggle floating mode on focused window |
| `Alt + Left-Drag` / `Alt + Right-Drag` | Move / resize window (auto-floats tiled windows) |
| `Alt + H` / `Alt + L` | Shrink / expand split ratio (`25%`–`80%`) |
| `Alt + R` | Reload `lullabywm.conf` live |
| `Alt + 1..4` or click workspace pill | Switch to workspace 1–4 |
| `Alt + Shift + 1..4` | Move focused window to workspace 1–4 |
| Click taskbar window button | Focus and raise that window |
