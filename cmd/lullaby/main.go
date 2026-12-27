package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"lullaby/internal/codegen"
	"lullaby/internal/lexer"
	"lullaby/internal/parser"
)

func compileSourceToBinary(src, outBin string, extraFlags []string) error {
	p := parser.New(lexer.New(src))
	prog := p.ParseProgram()
	if len(p.Errors) > 0 {
		return fmt.Errorf("parse error:\n  %s", strings.Join(p.Errors, "\n  "))
	}

	cCode, err := codegen.Generate(prog)
	if err != nil {
		return fmt.Errorf("codegen error: %w", err)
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

	args := append([]string{cFile, "-O2", "-o", outBin}, extraFlags...)
	cmd := exec.Command("clang", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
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
		isPersistent := strings.HasPrefix(line, "let ") ||
			strings.HasPrefix(line, "fn ") ||
			strings.HasPrefix(line, "struct ") ||
			strings.HasPrefix(line, "import_c ") ||
			strings.HasPrefix(line, "extern ") ||
			(strings.Contains(line, "=") && !strings.Contains(line, "=="))

		candidate := strings.Join(append(append([]string{}, history...), line), "\n")
		tmpBin := filepath.Join(os.TempDir(), "lullaby-repl-bin")
		if err := compileSourceToBinary(candidate, tmpBin, nil); err != nil {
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

	if len(os.Args) < 3 {
		fmt.Println("usage:")
		fmt.Println("  lullaby repl")
		fmt.Println("  lullaby run <file.lly> [clang-flags...]")
		fmt.Println("  lullaby build <file.lly> [-o output] [clang-flags...]")
		os.Exit(1)
	}

	subcmd := os.Args[1]
	srcFile := os.Args[2]
	rest := os.Args[3:]

	srcBytes, err := os.ReadFile(srcFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	src := string(srcBytes)

	switch subcmd {
	case "run":
		tmpBin := filepath.Join(os.TempDir(), "lullaby-run-bin")
		defer os.Remove(tmpBin)
		if err := compileSourceToBinary(src, tmpBin, rest); err != nil {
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
		var flags []string
		for i := 0; i < len(rest); i++ {
			if rest[i] == "-o" && i+1 < len(rest) {
				outBin = rest[i+1]
				i++
			} else {
				flags = append(flags, rest[i])
			}
		}
		if err := compileSourceToBinary(src, outBin, flags); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("Built ./%s\n", outBin)

	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (use 'repl', 'run', or 'build')\n", subcmd)
		os.Exit(1)
	}
}
