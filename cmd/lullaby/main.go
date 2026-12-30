package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"lullaby/internal/codegen"
	"lullaby/internal/lexer"
	"lullaby/internal/parser"
)

func findCCompiler(fastMode bool) (string, error) {
	if cc := os.Getenv("CC"); cc != "" {
		if path, err := exec.LookPath(cc); err == nil {
			return path, nil
		}
	}
	candidates := []string{"clang", "gcc", "cc"}
	if fastMode {
		candidates = []string{"tcc", "clang", "gcc", "cc"}
	}
	for _, cc := range candidates {
		if path, err := exec.LookPath(cc); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("no C compiler found (install clang, gcc, or tcc, or set CC)")
}

func isTCC(ccPath string) bool {
	base := strings.ToLower(filepath.Base(ccPath))
	base = strings.TrimSuffix(base, ".exe")
	return base == "tcc"
}

func tempBinPath(name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(os.TempDir(), name)
}

func generateC(src string) (string, error) {
	p := parser.New(lexer.New(src))
	prog := p.ParseProgram()
	if len(p.Errors) > 0 {
		return "", fmt.Errorf("parse error:\n  %s", strings.Join(p.Errors, "\n  "))
	}

	cCode, err := codegen.Generate(prog)
	if err != nil {
		return "", fmt.Errorf("codegen error: %w", err)
	}
	return cCode, nil
}

func compileSourceToBinary(src, outBin string, extraFlags, optFlags []string, fastMode bool) error {
	cCode, err := generateC(src)
	if err != nil {
		return err
	}

	cc, err := findCCompiler(fastMode)
	if err != nil {
		return err
	}

	tmpDir, err := os.MkdirTemp("", "lullaby-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	cFile := filepath.Join(tmpDir, "out.c")
	if err := os.WriteFile(cFile, []byte(cCode), 0644); err != nil {
		return err
	}

	args := []string{cFile}
	// TinyCC ignores/rejects flags like -O3 -march=native.
	if !isTCC(cc) {
		args = append(args, optFlags...)
	}
	args = append(args, "-o", outBin)
	args = append(args, extraFlags...)
	cmd := exec.Command(cc, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// hasStandaloneAssign reports whether line contains an assignment operator
// (=, +=, -=, *=, /=, %=) outside string literals, ignoring ==, !=, <=, >=.
func hasStandaloneAssign(line string) bool {
	inStr := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inStr {
			if ch == '\\' {
				i++
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			continue
		}
		if ch == '=' {
			var prev, next byte
			if i > 0 {
				prev = line[i-1]
			}
			if i+1 < len(line) {
				next = line[i+1]
			}
			if next == '=' || prev == '=' || prev == '!' || prev == '<' || prev == '>' {
				continue
			}
			return true
		}
	}
	return false
}

func runRepl() {
	fmt.Println("Lullaby REPL (type 'exit' to quit, 'reset' to clear state)")
	scanner := bufio.NewScanner(os.Stdin)
	var history []string

	for {
		fmt.Print("ly> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			break
		}
		if line == "reset" {
			history = nil
			fmt.Println("State cleared.")
			continue
		}

		// Keep declarations/assignments in session history; run print/exprs once
		isNonAssignStmt := strings.HasPrefix(line, "print ") ||
			strings.HasPrefix(line, "if ") ||
			strings.HasPrefix(line, "while ") ||
			strings.HasPrefix(line, "for ") ||
			strings.HasPrefix(line, "return ") ||
			line == "break" || line == "break;" || strings.HasPrefix(line, "break ") ||
			line == "continue" || line == "continue;" || strings.HasPrefix(line, "continue ")
		isPersistent := strings.HasPrefix(line, "let ") ||
			strings.HasPrefix(line, "fn ") ||
			strings.HasPrefix(line, "struct ") ||
			strings.HasPrefix(line, "import_c ") ||
			strings.HasPrefix(line, "extern ") ||
			(!isNonAssignStmt && hasStandaloneAssign(line))

		candidate := strings.Join(append(append([]string{}, history...), line), "\n")
		tmpBin := tempBinPath("lullaby-repl-bin")
		if err := compileSourceToBinary(candidate, tmpBin, nil, []string{"-O0"}, true); err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}

		if isPersistent {
			history = append(history, line)
		} else {
			cmd := exec.Command(tmpBin)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
		}
		_ = os.Remove(tmpBin)
	}
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "repl" {
		runRepl()
		return
	}

	if len(os.Args) >= 2 && os.Args[1] == "init" {
		target := "hello.lly"
		if len(os.Args) >= 3 {
			target = os.Args[2]
		}
		if _, err := os.Stat(target); err == nil {
			fmt.Fprintf(os.Stderr, "%s already exists\n", target)
			os.Exit(1)
		}
		starter := "print \"Hello from Lullaby!\";\n"
		if err := os.WriteFile(target, []byte(starter), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("Created %s\n", target)
		return
	}

	if len(os.Args) < 3 {
		fmt.Println("usage:")
		fmt.Println("  lullaby repl")
		fmt.Println("  lullaby init [file.lly]")
		fmt.Println("  lullaby emit-c <file.lly>")
		fmt.Println("  lullaby run <file.lly> [--fast|--release] [c-compiler-flags...]")
		fmt.Println("  lullaby build <file.lly> [-o output] [--fast|--release] [c-compiler-flags...]")
		os.Exit(1)
	}

	subcmd := os.Args[1]
	srcFile := os.Args[2]
	rawRest := os.Args[3:]

	optFlags := []string{"-O2"}
	fastMode := false
	var rest []string
	for _, f := range rawRest {
		switch f {
		case "--fast", "-O0":
			optFlags = []string{"-O0"}
			fastMode = true
		case "--release", "-O3":
			optFlags = []string{"-O3", "-march=native"}
			fastMode = false
		default:
			rest = append(rest, f)
		}
	}

	srcBytes, err := os.ReadFile(srcFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	src := string(srcBytes)

	switch subcmd {
	case "emit-c":
		cCode, err := generateC(src)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Print(cCode)

	case "run":
		tmpBin := tempBinPath("lullaby-run-bin")
		defer os.Remove(tmpBin)
		if err := compileSourceToBinary(src, tmpBin, rest, optFlags, fastMode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		runCmd := exec.Command(tmpBin)
		runCmd.Stdin = os.Stdin
		runCmd.Stdout = os.Stdout
		runCmd.Stderr = os.Stderr
		if err := runCmd.Run(); err != nil {
			os.Exit(1)
		}

	case "build":
		outBin := strings.TrimSuffix(filepath.Base(srcFile), filepath.Ext(srcFile))
		explicitOut := false
		var flags []string
		for i := 0; i < len(rest); i++ {
			if rest[i] == "-o" && i+1 < len(rest) {
				outBin = rest[i+1]
				explicitOut = true
				i++
			} else {
				flags = append(flags, rest[i])
			}
		}
		if !explicitOut && runtime.GOOS == "windows" {
			outBin += ".exe"
		}
		if err := compileSourceToBinary(src, outBin, flags, optFlags, fastMode); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("Built ./%s\n", outBin)

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (use 'repl', 'init', 'emit-c', 'run', or 'build')\n", subcmd)
		os.Exit(1)
	}
}
