#!/usr/bin/env sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
ROOT_DIR=$(CDPATH= cd -- "$SCRIPT_DIR/.." && pwd)

# Locate the lullaby binary.
LULLABY_BIN="${LULLABY:-}"
if [ -z "$LULLABY_BIN" ]; then
    if [ -x "$ROOT_DIR/lullaby" ]; then
        LULLABY_BIN="$ROOT_DIR/lullaby"
    elif [ -x "$ROOT_DIR/lullaby.exe" ]; then
        LULLABY_BIN="$ROOT_DIR/lullaby.exe"
    elif command -v lullaby >/dev/null 2>&1; then
        LULLABY_BIN=$(command -v lullaby)
    else
        echo "error: lullaby binary not found. Build it with 'go build -o lullaby ./cmd/lullaby' or set LULLABY=/path/to/lullaby." >&2
        exit 1
    fi
fi

HAVE_RUSTC=0
if command -v rustc >/dev/null 2>&1; then
    HAVE_RUSTC=1
fi

# Detect millisecond timer backend (prefer native GNU date %s%3N for low overhead).
TIMER_MODE="sec"
SAMPLE=$(date +%s%3N 2>/dev/null || true)
case "$SAMPLE" in
    ''|*[!0-9]*)
        if command -v python3 >/dev/null 2>&1; then
            TIMER_MODE="python3"
        elif command -v python >/dev/null 2>&1; then
            TIMER_MODE="python"
        else
            TIMER_MODE="sec"
        fi
        ;;
    *)
        TIMER_MODE="date_ms"
        ;;
esac

now_ms() {
    case "$TIMER_MODE" in
        date_ms) date +%s%3N ;;
        python3) python3 -c 'import time; print(int(time.time() * 1000))' ;;
        python) python -c 'import time; print(int(time.time() * 1000))' ;;
        *) echo "$(date +%s)000" ;;
    esac
}

TMP_DIR=$(mktemp -d "${TMPDIR:-/tmp}/lullaby-bench.XXXXXX")
trap 'rm -rf "$TMP_DIR"' EXIT INT TERM

printf '%-12s %-18s %12s %12s %18s\n' "Benchmark" "Target" "Compile(ms)" "Run(ms)" "Output"
printf '%-12s %-18s %12s %12s %18s\n' "---------" "------" "-----------" "-------" "------"

bench_one() {
    name="$1"
    label="$2"
    bin_path="$3"
    shift 3

    t0=$(now_ms)
    "$@" >/dev/null
    t1=$(now_ms)
    compile_ms=$((t1 - t0))

    t2=$(now_ms)
    out=$("$bin_path")
    t3=$(now_ms)
    run_ms=$((t3 - t2))

    printf '%-12s %-18s %12d %12d %18s\n' "$name" "$label" "$compile_ms" "$run_ms" "$out"
}

for bench in fib loop_sum str_concat; do
    lly_src="$SCRIPT_DIR/$bench.lly"
    rs_src="$SCRIPT_DIR/$bench.rs"

    bench_one "$bench" "lullaby --release" "$TMP_DIR/${bench}_rel" \
        "$LULLABY_BIN" build "$lly_src" --release -o "$TMP_DIR/${bench}_rel"

    bench_one "$bench" "lullaby --fast" "$TMP_DIR/${bench}_fast" \
        "$LULLABY_BIN" build "$lly_src" --fast -o "$TMP_DIR/${bench}_fast"

    if [ "$HAVE_RUSTC" -eq 1 ] && [ -f "$rs_src" ]; then
        bench_one "$bench" "rustc -O" "$TMP_DIR/${bench}_rs" \
            rustc -O "$rs_src" -o "$TMP_DIR/${bench}_rs"
    fi
done

if [ "$HAVE_RUSTC" -eq 0 ]; then
    echo ""
    echo "Note: rustc not found; skipped Rust comparison rows."
fi
