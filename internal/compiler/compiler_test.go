package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"lullaby/internal/ast"
	"lullaby/internal/codegen"
	"lullaby/internal/lexer"
	"lullaby/internal/parser"
)

func parseAndCheck(t *testing.T, src string) *ast.Program {
	t.Helper()
	p := parser.New(lexer.New(src))
	prog := p.ParseProgram()
	if len(p.Errors) > 0 {
		t.Fatalf("unexpected parse errors:\n  %s", strings.Join(p.Errors, "\n  "))
	}
	return prog
}

func TestLexerNewTokens(t *testing.T) {
	input := "true false break continue\n+= -= *= /= %=\n% <= >= ->"
	want := []struct {
		typ  lexer.TokenType
		lit  string
		line int
	}{
		{lexer.TRUE, "true", 1},
		{lexer.FALSE, "false", 1},
		{lexer.BREAK, "break", 1},
		{lexer.CONTINUE, "continue", 1},
		{lexer.PLUS_EQ, "+=", 2},
		{lexer.MINUS_EQ, "-=", 2},
		{lexer.STAR_EQ, "*=", 2},
		{lexer.SLASH_EQ, "/=", 2},
		{lexer.PERCENT_EQ, "%=", 2},
		{lexer.PERCENT, "%", 3},
		{lexer.LTE, "<=", 3},
		{lexer.GTE, ">=", 3},
		{lexer.ARROW, "->", 3},
		{lexer.EOF, "", 3},
	}

	l := lexer.New(input)
	for i, w := range want {
		tok := l.NextToken()
		if tok.Type != w.typ || tok.Literal != w.lit || tok.Line != w.line {
			t.Fatalf("token[%d]: got {Type:%s Literal:%q Line:%d}, want {Type:%s Literal:%q Line:%d}",
				i, tok.Type, tok.Literal, tok.Line, w.typ, w.lit, w.line)
		}
	}
}

func TestParserNewFeatures(t *testing.T) {
	src := strings.Join([]string{
		"struct User { name: str, age: int }",
		"struct Box { x, y }",
		"extern fn getenv(name: str) -> str;",
		"fn greet(name: str) -> str {",
		"    return \"hi \" + name;",
		"}",
		"let flag = true;",
		"let off = false;",
		"let x = 1;",
		"x += 2;",
		"x -= 1;",
		"x *= 3;",
		"x /= 2;",
		"x %= 4;",
		"let u = User { name: \"Ada\", age: 30 };",
		"u.age += 5;",
		"let nums = [1, 2, 3];",
		"nums[0] += 10;",
		"let cmp = 1 + 2 % 3 <= 4;",
		"let cmp2 = 5 >= 5;",
		"for (let i = 0; i < 10; i += 1) {",
		"    if (i == 2) { continue; }",
		"    if (i == 5) { break; }",
		"}",
		"print \"a\", 1, true;",
	}, "\n")

	prog := parseAndCheck(t, src)
	if len(prog.Statements) != 20 {
		t.Fatalf("expected 20 top-level statements, got %d", len(prog.Statements))
	}

	userStmt, ok := prog.Statements[0].(*ast.StructStmt)
	if !ok {
		t.Fatalf("stmt[0]: expected *ast.StructStmt, got %T", prog.Statements[0])
	}
	if userStmt.Line != 1 || userStmt.Name != "User" || len(userStmt.Fields) != 2 {
		t.Fatalf("unexpected User struct: %+v", userStmt)
	}
	if userStmt.Fields[0].Name != "name" || userStmt.Fields[0].Type != "str" {
		t.Fatalf("unexpected User.name field: %+v", userStmt.Fields[0])
	}
	if userStmt.Fields[1].Name != "age" || userStmt.Fields[1].Type != "int" {
		t.Fatalf("unexpected User.age field: %+v", userStmt.Fields[1])
	}

	boxStmt, ok := prog.Statements[1].(*ast.StructStmt)
	if !ok || len(boxStmt.Fields) != 2 || boxStmt.Fields[0].Type != "int" || boxStmt.Fields[1].Type != "int" {
		t.Fatalf("expected untyped Box fields to default to int, got %+v", prog.Statements[1])
	}

	extStmt, ok := prog.Statements[2].(*ast.ExternFnStmt)
	if !ok || extStmt.ReturnType != "str" || extStmt.Line != 3 {
		t.Fatalf("unexpected ExternFnStmt: %+v", prog.Statements[2])
	}

	fnStmt, ok := prog.Statements[3].(*ast.FnStmt)
	if !ok || fnStmt.ReturnType != "str" || len(fnStmt.Params) != 1 || fnStmt.Params[0].Type != "str" {
		t.Fatalf("unexpected FnStmt: %+v", prog.Statements[3])
	}

	trueLet, ok := prog.Statements[4].(*ast.LetStmt)
	if !ok {
		t.Fatalf("stmt[4]: expected *ast.LetStmt, got %T", prog.Statements[4])
	}
	if b, ok := trueLet.Value.(*ast.BoolExpr); !ok || !b.Value {
		t.Fatalf("expected BoolExpr(true), got %#v", trueLet.Value)
	}

	falseLet, ok := prog.Statements[5].(*ast.LetStmt)
	if !ok {
		t.Fatalf("stmt[5]: expected *ast.LetStmt, got %T", prog.Statements[5])
	}
	if b, ok := falseLet.Value.(*ast.BoolExpr); !ok || b.Value {
		t.Fatalf("expected BoolExpr(false), got %#v", falseLet.Value)
	}

	wantOps := []string{"+", "-", "*", "/", "%"}
	for i, op := range wantOps {
		assign, ok := prog.Statements[7+i].(*ast.AssignStmt)
		if !ok {
			t.Fatalf("stmt[%d]: expected *ast.AssignStmt, got %T", 7+i, prog.Statements[7+i])
		}
		infix, ok := assign.Value.(*ast.InfixExpr)
		if !ok || infix.Operator != op {
			t.Fatalf("stmt[%d]: expected compound infix op %q, got %#v", 7+i, op, assign.Value)
		}
	}

	fieldAssign, ok := prog.Statements[13].(*ast.FieldAssignStmt)
	if !ok {
		t.Fatalf("stmt[13]: expected *ast.FieldAssignStmt, got %T", prog.Statements[13])
	}
	fieldInfix, ok := fieldAssign.Value.(*ast.InfixExpr)
	if !ok || fieldInfix.Operator != "+" {
		t.Fatalf("expected FieldAssignStmt desugared '+', got %#v", fieldAssign.Value)
	}
	if _, ok := fieldInfix.Left.(*ast.FieldExpr); !ok {
		t.Fatalf("expected FieldExpr on left of compound field assign, got %T", fieldInfix.Left)
	}

	idxAssign, ok := prog.Statements[15].(*ast.IndexAssignStmt)
	if !ok {
		t.Fatalf("stmt[15]: expected *ast.IndexAssignStmt, got %T", prog.Statements[15])
	}
	idxInfix, ok := idxAssign.Value.(*ast.InfixExpr)
	if !ok || idxInfix.Operator != "+" {
		t.Fatalf("expected IndexAssignStmt desugared '+', got %#v", idxAssign.Value)
	}
	if _, ok := idxInfix.Left.(*ast.IndexExpr); !ok {
		t.Fatalf("expected IndexExpr on left of compound index assign, got %T", idxInfix.Left)
	}

	cmpLet, ok := prog.Statements[16].(*ast.LetStmt)
	if !ok {
		t.Fatalf("stmt[16]: expected *ast.LetStmt, got %T", prog.Statements[16])
	}
	lte, ok := cmpLet.Value.(*ast.InfixExpr)
	if !ok || lte.Operator != "<=" {
		t.Fatalf("expected outer '<=', got %#v", cmpLet.Value)
	}
	add, ok := lte.Left.(*ast.InfixExpr)
	if !ok || add.Operator != "+" {
		t.Fatalf("expected '+' inside '<=', got %#v", lte.Left)
	}
	mod, ok := add.Right.(*ast.InfixExpr)
	if !ok || mod.Operator != "%" {
		t.Fatalf("expected '%%' tighter than '+', got %#v", add.Right)
	}

	cmp2Let, ok := prog.Statements[17].(*ast.LetStmt)
	if !ok {
		t.Fatalf("stmt[17]: expected *ast.LetStmt, got %T", prog.Statements[17])
	}
	if gte, ok := cmp2Let.Value.(*ast.InfixExpr); !ok || gte.Operator != ">=" {
		t.Fatalf("expected '>=', got %#v", cmp2Let.Value)
	}

	forStmt, ok := prog.Statements[18].(*ast.ForStmt)
	if !ok {
		t.Fatalf("stmt[18]: expected *ast.ForStmt, got %T", prog.Statements[18])
	}
	if len(forStmt.Body.Statements) != 2 {
		t.Fatalf("expected 2 statements in for body, got %d", len(forStmt.Body.Statements))
	}
	ifIf, ok := forStmt.Body.Statements[0].(*ast.IfStmt)
	if !ok {
		t.Fatalf("expected *ast.IfStmt for continue, got %T", forStmt.Body.Statements[0])
	}
	if _, ok := ifIf.Consequence.Statements[0].(*ast.ContinueStmt); !ok {
		t.Fatalf("expected *ast.ContinueStmt, got %T", ifIf.Consequence.Statements[0])
	}
	brIf, ok := forStmt.Body.Statements[1].(*ast.IfStmt)
	if !ok {
		t.Fatalf("expected *ast.IfStmt for break, got %T", forStmt.Body.Statements[1])
	}
	if _, ok := brIf.Consequence.Statements[0].(*ast.BreakStmt); !ok {
		t.Fatalf("expected *ast.BreakStmt, got %T", brIf.Consequence.Statements[0])
	}

	printStmt, ok := prog.Statements[19].(*ast.PrintStmt)
	if !ok || len(printStmt.Values) != 3 || printStmt.Line != 25 {
		t.Fatalf("unexpected multi-arg PrintStmt: %+v", prog.Statements[19])
	}
}

func TestParserRejectsComplexIndexCompoundAssign(t *testing.T) {
	src := "let nums = [1, 2, 3];\nlet i = 0;\nnums[i + 1] += 2;\n"
	p := parser.New(lexer.New(src))
	p.ParseProgram()
	if len(p.Errors) == 0 {
		t.Fatalf("expected parse error for complex index compound assignment")
	}
	if !strings.Contains(p.Errors[0], "line 3:") {
		t.Fatalf("expected line 3 in error, got %q", p.Errors[0])
	}
}

func TestCodegenPreludeAndFeatures(t *testing.T) {
	src := strings.Join([]string{
		"struct User { name: str, age: int }",
		"fn greet(name: str) -> str {",
		"    return \"hi \" + name;",
		"}",
		"let u = User { name: greet(\"Ada\"), age: 30 };",
		"let eq = u.name == \"hi Ada\";",
		"let ne = u.name != \"Bob\";",
		"let n = len(u.name);",
		"let s = int_to_str(n);",
		"let w = write_file(\"out.txt\", s);",
		"let r = read_file(\"out.txt\");",
		"let total = 0;",
		"for (let i = 0; i < 5; i += 1) {",
		"    if (i == 2) { continue; }",
		"    if (i == 4) { break; }",
		"    total += i;",
		"}",
		"print r, eq, ne, total, true, false;",
	}, "\n")

	prog := parseAndCheck(t, src)
	cCode, err := codegen.Generate(prog)
	if err != nil {
		t.Fatalf("codegen error: %v", err)
	}

	checks := []string{
		"ly_arena_alloc",
		"ly_arena_free",
		"atexit(ly_arena_free)",
		"ly_read_file",
		"ly_write_file",
		"ly_int_to_str",
		"strcmp(",
		"strlen(",
		"#ifndef _WIN32",
		"#include <unistd.h>",
		"while (1) {",
		"_ly_first_1",
		"const char* greet(const char* name)",
		"const char* name;",
		"printf(\"%s %lld %lld %lld %lld %lld\\n\"",
	}
	for _, want := range checks {
		if !strings.Contains(cCode, want) {
			t.Errorf("generated C missing %q", want)
		}
	}
}

func TestCodegenErrorIncludesLineNumber(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "undefined variable",
			src:  "let a = 1;\nlet b = 2;\nprint missing_var;\n",
			want: "line 3:",
		},
		{
			name: "typed struct field mismatch",
			src:  "struct User { name: str, age: int }\nlet u = User { name: \"Ada\", age: 30 };\nu.name = 123;\n",
			want: "line 3:",
		},
		{
			name: "unknown struct field",
			src:  "struct User { name: str, age: int }\nlet u = User { name: \"Ada\", age: 30 };\nprint u.nope;\n",
			want: "line 3:",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prog := parseAndCheck(t, tc.src)
			_, err := codegen.Generate(prog)
			if err == nil {
				t.Fatalf("expected codegen error, got nil")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %q", tc.want, err.Error())
			}
		})
	}
}

func TestParseAndCodegenExamples(t *testing.T) {
	files := []string{
		filepath.Join("..", "..", "examples", "full_test.lly"),
		filepath.Join("..", "..", "examples", "fib.lly"),
		filepath.Join("..", "..", "wm.lly"),
	}

	for _, path := range files {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("failed to read %s: %v", path, err)
			}
			prog := parseAndCheck(t, string(data))
			cCode, err := codegen.Generate(prog)
			if err != nil {
				t.Fatalf("codegen failed for %s: %v", path, err)
			}
			if !strings.Contains(cCode, "int main(void)") {
				t.Fatalf("generated C for %s missing int main(void)", path)
			}
		})
	}
}

func findTestCC() (string, error) {
	for _, cc := range []string{"clang", "gcc"} {
		if path, err := exec.LookPath(cc); err == nil {
			return path, nil
		}
	}
	return "", exec.ErrNotFound
}

func TestEndToEndCompileAndRun(t *testing.T) {
	cc, err := findTestCC()
	if err != nil {
		t.Skip("no C compiler (clang or gcc) found in PATH")
	}

	tmpDir := t.TempDir()
	dataFile := filepath.ToSlash(filepath.Join(tmpDir, "data.txt"))

	src := strings.Join([]string{
		"struct User { name: str, age: int }",
		"fn welcome(name: str) -> str {",
		"    return greet(name);",
		"}",
		"fn greet(name: str) -> str {",
		"    return \"hello \" + name;",
		"}",
		"print true, false;",
		"let sum = 0;",
		"for (let i = 0; i < 10; i += 1) {",
		"    if (i == 3 || i == 5) {",
		"        continue;",
		"    }",
		"    if (i == 8) {",
		"        break;",
		"    }",
		"    sum += i;",
		"}",
		"print sum;",
		"let v = 10;",
		"v += 5;",
		"v -= 3;",
		"v *= 4;",
		"v /= 6;",
		"v %= 5;",
		"print v;",
		"print welcome(\"world\");",
		"let u = User { name: \"Ada\", age: 30 };",
		"u.age += 7;",
		"print u.name, u.age;",
		"print \"x\", 42, true;",
		"let ok = write_file(\"" + dataFile + "\", \"arena-ok\");",
		"let content = read_file(\"" + dataFile + "\");",
		"print ok, content;",
		"print len(\"hello\");",
		"let sa = \"abc\";",
		"let sb = \"abc\";",
		"let sc = \"xyz\";",
		"print sa == sb, sa == sc, sa != sc, sa != sb;",
		"print 10 % 3, 3 <= 3, 4 <= 3, 3 >= 3, 2 >= 3;",
	}, "\n")

	prog := parseAndCheck(t, src)
	cCode, err := codegen.Generate(prog)
	if err != nil {
		t.Fatalf("codegen error: %v", err)
	}

	cFile := filepath.Join(tmpDir, "e2e.c")
	binFile := filepath.Join(tmpDir, "e2e")
	if runtime.GOOS == "windows" {
		binFile += ".exe"
	}
	if err := os.WriteFile(cFile, []byte(cCode), 0644); err != nil {
		t.Fatalf("write C file: %v", err)
	}

	compileCmd := exec.Command(cc, cFile, "-O0", "-o", binFile)
	if out, err := compileCmd.CombinedOutput(); err != nil {
		t.Fatalf("C compile failed: %v\n%s", err, string(out))
	}

	runCmd := exec.Command(binFile)
	out, err := runCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("binary run failed: %v\n%s", err, string(out))
	}

	got := strings.ReplaceAll(strings.TrimSpace(string(out)), "\r\n", "\n")
	want := strings.Join([]string{
		"1 0",
		"20",
		"3",
		"hello world",
		"Ada 37",
		"x 42 1",
		"1 arena-ok",
		"5",
		"1 0 1 0",
		"1 1 0 1 0",
	}, "\n")

	if got != want {
		t.Fatalf("unexpected output:\ngot:\n%s\nwant:\n%s", got, want)
	}
}
