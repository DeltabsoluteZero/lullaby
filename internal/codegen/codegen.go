package codegen

import (
	"fmt"
	"strings"

	"lullaby/internal/ast"
)

type Generator struct {
	headers strings.Builder
	types   strings.Builder
	funcs   strings.Builder
	main    strings.Builder
	vars    map[string]string
	structs map[string]bool
	depth   int
}

func Generate(prog *ast.Program) (string, error) {
	g := &Generator{
		vars:    make(map[string]string),
		structs: make(map[string]bool),
		depth:   1,
	}

	var mainStmts []ast.Statement
	for _, stmt := range prog.Statements {
		switch s := stmt.(type) {
		case *ast.ImportCStmt:
			if strings.HasPrefix(s.Header, "<") {
				fmt.Fprintf(&g.headers, "#include %s\n", s.Header)
			} else {
				fmt.Fprintf(&g.headers, "#include %q\n", s.Header)
			}
		case *ast.StructStmt:
			g.emitStruct(s)
		case *ast.ExternFnStmt:
			fmt.Fprintf(&g.funcs, "// extern %s\n", s.Name)
		case *ast.FnStmt:
			if err := g.emitFn(s); err != nil {
				return "", err
			}
		default:
			mainStmts = append(mainStmts, stmt)
		}
	}

	g.vars = make(map[string]string)
	g.depth = 1
	for _, stmt := range mainStmts {
		if err := g.emitStmt(&g.main, stmt); err != nil {
			return "", err
		}
	}

	var out strings.Builder
	out.WriteString("#include <stdio.h>\n")
	out.WriteString("#include <stdint.h>\n")
	out.WriteString("#include <stdlib.h>\n")
	out.WriteString("#include <string.h>\n")
	out.WriteString("#ifndef _WIN32\n#include <unistd.h>\n#endif\n")
	out.WriteString(g.headers.String())
	out.WriteString("\n")
	out.WriteString("static const char* ly_str_concat(const char* a, const char* b) {\n")
	out.WriteString("    size_t la = strlen(a), lb = strlen(b);\n")
	out.WriteString("    char* res = (char*)malloc(la + lb + 1);\n")
	out.WriteString("    memcpy(res, a, la);\n")
	out.WriteString("    memcpy(res + la, b, lb + 1);\n")
	out.WriteString("    return res;\n")
	out.WriteString("}\n\n")
	out.WriteString("static const char* ly_int_to_str(int64_t n) {\n")
	out.WriteString("    char* buf = (char*)malloc(32);\n")
	out.WriteString("    snprintf(buf, 32, \"%lld\", (long long)n);\n")
	out.WriteString("    return buf;\n")
	out.WriteString("}\n\n")
	out.WriteString("static const char* ly_read_file(const char* path) {\n")
	out.WriteString("    FILE* f = fopen(path, \"rb\");\n")
	out.WriteString("    if (!f) return \"\";\n")
	out.WriteString("    fseek(f, 0, SEEK_END);\n")
	out.WriteString("    long sz = ftell(f);\n")
	out.WriteString("    fseek(f, 0, SEEK_SET);\n")
	out.WriteString("    if (sz < 0) { fclose(f); return \"\"; }\n")
	out.WriteString("    char* buf = (char*)malloc((size_t)sz + 1);\n")
	out.WriteString("    if (!buf) { fclose(f); return \"\"; }\n")
	out.WriteString("    size_t n = fread(buf, 1, (size_t)sz, f);\n")
	out.WriteString("    buf[n] = '\\0';\n")
	out.WriteString("    fclose(f);\n")
	out.WriteString("    return buf;\n")
	out.WriteString("}\n\n")
	out.WriteString("static int64_t ly_write_file(const char* path, const char* text) {\n")
	out.WriteString("    FILE* f = fopen(path, \"wb\");\n")
	out.WriteString("    if (!f) return 0;\n")
	out.WriteString("    size_t len = strlen(text);\n")
	out.WriteString("    size_t written = fwrite(text, 1, len, f);\n")
	out.WriteString("    fclose(f);\n")
	out.WriteString("    return written == len ? 1 : 0;\n")
	out.WriteString("}\n\n")
	out.WriteString(g.types.String())
	out.WriteString(g.funcs.String())
	out.WriteString("int main(void) {\n")
	out.WriteString(g.main.String())
	out.WriteString("    return 0;\n}\n")
	return out.String(), nil
}

func (g *Generator) indent() string {
	return strings.Repeat("    ", g.depth)
}

func stripOuterParens(s string) string {
	if len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		return s[1 : len(s)-1]
	}
	return s
}

func (g *Generator) cTypeFor(t string) string {
	switch t {
	case "str":
		return "const char*"
	case "int":
		return "int64_t"
	default:
		return t
	}
}

func (g *Generator) emitStruct(s *ast.StructStmt) {
	g.structs[s.Name] = true
	fmt.Fprintf(&g.types, "typedef struct {\n")
	for _, f := range s.Fields {
		fmt.Fprintf(&g.types, "    int64_t %s;\n", f)
	}
	fmt.Fprintf(&g.types, "} %s;\n\n", s.Name)
}

func (g *Generator) emitFn(s *ast.FnStmt) error {
	savedVars := g.vars
	g.vars = make(map[string]string)

	var params []string
	for _, p := range s.Params {
		g.vars[p.Name] = p.Type
		params = append(params, g.cTypeFor(p.Type)+" "+p.Name)
	}
	paramList := "void"
	if len(params) > 0 {
		paramList = strings.Join(params, ", ")
	}

	fmt.Fprintf(&g.funcs, "int64_t %s(%s) {\n", s.Name, paramList)
	g.depth = 1
	for _, inner := range s.Body.Statements {
		if err := g.emitStmt(&g.funcs, inner); err != nil {
			return err
		}
	}
	g.funcs.WriteString("    return 0;\n}\n\n")

	g.vars = savedVars
	return nil
}

func (g *Generator) emitStmt(buf *strings.Builder, stmt ast.Statement) error {
	switch s := stmt.(type) {
	case *ast.LetStmt:
		if arr, ok := s.Value.(*ast.ArrayExpr); ok {
			g.vars[s.Name] = "arr"
			var elems []string
			for _, el := range arr.Elements {
				ec, _, err := g.emitExpr(el)
				if err != nil {
					return err
				}
				elems = append(elems, ec)
			}
			fmt.Fprintf(buf, "%sint64_t %s[] = {%s};\n", g.indent(), s.Name, strings.Join(elems, ", "))
			fmt.Fprintf(buf, "%sint64_t %s_len = %d;\n", g.indent(), s.Name, len(elems))
			return nil
		}

		exprC, typ, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		g.vars[s.Name] = typ
		fmt.Fprintf(buf, "%s%s %s = %s;\n", g.indent(), g.cTypeFor(typ), s.Name, exprC)

	case *ast.AssignStmt:
		expectedType, ok := g.vars[s.Name]
		if !ok {
			return fmt.Errorf("cannot assign to undefined variable: %s", s.Name)
		}
		exprC, typ, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		if expectedType != typ {
			return fmt.Errorf("type mismatch assigning %s to %s (%s)", typ, s.Name, expectedType)
		}
		fmt.Fprintf(buf, "%s%s = %s;\n", g.indent(), s.Name, exprC)

	case *ast.FieldAssignStmt:
		objType, ok := g.vars[s.Object]
		if !ok || !g.structs[objType] {
			return fmt.Errorf("%s is not a struct", s.Object)
		}
		valC, _, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s%s.%s = %s;\n", g.indent(), s.Object, s.Field, valC)

	case *ast.IndexAssignStmt:
		if g.vars[s.Name] != "arr" {
			return fmt.Errorf("%s is not an array", s.Name)
		}
		idxC, _, err := g.emitExpr(s.Index)
		if err != nil {
			return err
		}
		valC, _, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s%s[%s] = %s;\n", g.indent(), s.Name, idxC, valC)

	case *ast.PrintStmt:
		exprC, typ, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		if typ == "str" {
			fmt.Fprintf(buf, "%sprintf(\"%%s\\n\", %s);\n", g.indent(), exprC)
		} else {
			fmt.Fprintf(buf, "%sprintf(\"%%lld\\n\", (long long)(%s));\n", g.indent(), exprC)
		}

	case *ast.ReturnStmt:
		exprC, _, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sreturn %s;\n", g.indent(), exprC)

	case *ast.ExprStmt:
		exprC, _, err := g.emitExpr(s.Expr)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%s%s;\n", g.indent(), exprC)

	case *ast.IfStmt:
		condC, _, err := g.emitExpr(s.Condition)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sif (%s) {\n", g.indent(), stripOuterParens(condC))
		g.depth++
		for _, inner := range s.Consequence.Statements {
			if err := g.emitStmt(buf, inner); err != nil {
				return err
			}
		}
		g.depth--
		fmt.Fprintf(buf, "%s}", g.indent())

		if s.Alternative != nil {
			buf.WriteString(" else {\n")
			g.depth++
			for _, inner := range s.Alternative.Statements {
				if err := g.emitStmt(buf, inner); err != nil {
					return err
				}
			}
			g.depth--
			fmt.Fprintf(buf, "%s}", g.indent())
		}
		buf.WriteString("\n")

	case *ast.ForStmt:
		buf.WriteString(g.indent() + "{\n")
		g.depth++
		if s.Init != nil {
			if err := g.emitStmt(buf, s.Init); err != nil {
				return err
			}
		}
		condC, _, err := g.emitExpr(s.Condition)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%swhile (%s) {\n", g.indent(), stripOuterParens(condC))
		g.depth++
		for _, inner := range s.Body.Statements {
			if err := g.emitStmt(buf, inner); err != nil {
				return err
			}
		}
		if s.Post != nil {
			if err := g.emitStmt(buf, s.Post); err != nil {
				return err
			}
		}
		g.depth--
		buf.WriteString(g.indent() + "}\n")
		g.depth--
		buf.WriteString(g.indent() + "}\n")

	case *ast.WhileStmt:
		condC, _, err := g.emitExpr(s.Condition)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%swhile (%s) {\n", g.indent(), stripOuterParens(condC))
		g.depth++
		for _, inner := range s.Body.Statements {
			if err := g.emitStmt(buf, inner); err != nil {
				return err
			}
		}
		g.depth--
		fmt.Fprintf(buf, "%s}\n", g.indent())

	default:
		return fmt.Errorf("unsupported statement: %T", stmt)
	}
	return nil
}

func (g *Generator) emitExpr(expr ast.Expression) (string, string, error) {
	switch e := expr.(type) {
	case *ast.IntExpr:
		return fmt.Sprintf("%d", e.Value), "int", nil

	case *ast.StringExpr:
		return fmt.Sprintf("%q", e.Value), "str", nil

	case *ast.IdentExpr:
		typ, ok := g.vars[e.Value]
		if !ok {
			return "", "", fmt.Errorf("undefined variable: %s", e.Value)
		}
		return e.Value, typ, nil

	case *ast.StructLitExpr:
		if !g.structs[e.TypeName] {
			return "", "", fmt.Errorf("unknown struct type: %s", e.TypeName)
		}
		var inits []string
		for _, f := range e.Fields {
			vc, _, err := g.emitExpr(f.Value)
			if err != nil {
				return "", "", err
			}
			inits = append(inits, fmt.Sprintf(".%s = %s", f.Name, vc))
		}
		return fmt.Sprintf("(%s){%s}", e.TypeName, strings.Join(inits, ", ")), e.TypeName, nil

	case *ast.FieldExpr:
		leftC, lType, err := g.emitExpr(e.Left)
		if err != nil {
			return "", "", err
		}
		if !g.structs[lType] {
			return "", "", fmt.Errorf("cannot access field %s on non-struct %s", e.Field, leftC)
		}
		return fmt.Sprintf("%s.%s", leftC, e.Field), "int", nil

	case *ast.IndexExpr:
		leftC, lType, err := g.emitExpr(e.Left)
		if err != nil {
			return "", "", err
		}
		if lType != "arr" {
			return "", "", fmt.Errorf("cannot index non-array %s", leftC)
		}
		idxC, _, err := g.emitExpr(e.Index)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("%s[%s]", leftC, idxC), "int", nil

	case *ast.CallExpr:
		if e.Function == "read_file" && len(e.Args) == 1 {
			ac, _, err := g.emitExpr(e.Args[0])
			if err != nil { return "", "", err }
			return fmt.Sprintf("ly_read_file(%s)", ac), "str", nil
		}
		if e.Function == "write_file" && len(e.Args) == 2 {
			pC, _, err := g.emitExpr(e.Args[0])
			if err != nil { return "", "", err }
			cC, _, err := g.emitExpr(e.Args[1])
			if err != nil { return "", "", err }
			return fmt.Sprintf("ly_write_file(%s, %s)", pC, cC), "int", nil
		}
		if e.Function == "int_to_str" && len(e.Args) == 1 {
			ac, _, err := g.emitExpr(e.Args[0])
			if err != nil { return "", "", err }
			return fmt.Sprintf("ly_int_to_str(%s)", ac), "str", nil
		}
		if e.Function == "len" && len(e.Args) == 1 {
			if id, ok := e.Args[0].(*ast.IdentExpr); ok && g.vars[id.Value] == "arr" {
				return id.Value + "_len", "int", nil
			}
			ac, at, err := g.emitExpr(e.Args[0])
			if err != nil {
				return "", "", err
			}
			if at == "str" {
				return fmt.Sprintf("((int64_t)strlen(%s))", ac), "int", nil
			}
		}
		var argsC []string
		for _, arg := range e.Args {
			ac, _, err := g.emitExpr(arg)
			if err != nil {
				return "", "", err
			}
			argsC = append(argsC, ac)
		}
		return fmt.Sprintf("%s(%s)", e.Function, strings.Join(argsC, ", ")), "int", nil

	case *ast.PrefixExpr:
		right, typ, err := g.emitExpr(e.Right)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("(%s%s)", e.Operator, right), typ, nil

	case *ast.InfixExpr:
		left, lType, err := g.emitExpr(e.Left)
		if err != nil {
			return "", "", err
		}
		right, rType, err := g.emitExpr(e.Right)
		if err != nil {
			return "", "", err
		}
		if lType == "str" && rType == "str" && e.Operator == "+" {
			return fmt.Sprintf("ly_str_concat(%s, %s)", left, right), "str", nil
		}
		if lType == "str" && rType == "str" && (e.Operator == "==" || e.Operator == "!=") {
			return fmt.Sprintf("(strcmp(%s, %s) %s 0)", left, right, e.Operator), "int", nil
		}
		if lType != rType {
			return "", "", fmt.Errorf("type mismatch: cannot apply %s to %s and %s", e.Operator, lType, rType)
		}
		return fmt.Sprintf("(%s %s %s)", left, e.Operator, right), "int", nil

	default:
		return "", "", fmt.Errorf("unsupported expression: %T", expr)
	}
}
