package codegen

import (
	"fmt"
	"strings"

	"lullaby/internal/ast"
)

type Generator struct {
	headers       strings.Builder
	types         strings.Builder
	funcs         strings.Builder
	main          strings.Builder
	vars          map[string]string
	structs       map[string]bool
	structFields  map[string]map[string]string
	fnReturnTypes map[string]string
	depth         int
	curLine       int
	loopCounter   int
}

func Generate(prog *ast.Program) (string, error) {
	g := &Generator{
		vars:          make(map[string]string),
		structs:       make(map[string]bool),
		structFields:  make(map[string]map[string]string),
		fnReturnTypes: make(map[string]string),
		depth:         1,
	}

	var fnProtos strings.Builder
	// First pass: collect function/extern return types and emit C forward declarations for Lullaby functions.
	for _, stmt := range prog.Statements {
		switch s := stmt.(type) {
		case *ast.ExternFnStmt:
			ret := s.ReturnType
			if ret == "" {
				ret = "int"
			}
			g.fnReturnTypes[s.Name] = ret
		case *ast.FnStmt:
			ret := s.ReturnType
			if ret == "" {
				ret = "int"
			}
			g.fnReturnTypes[s.Name] = ret
			var params []string
			for _, p := range s.Params {
				pt := p.Type
				if pt == "" {
					pt = "int"
				}
				params = append(params, g.cTypeFor(pt)+" "+p.Name)
			}
			paramList := "void"
			if len(params) > 0 {
				paramList = strings.Join(params, ", ")
			}
			fmt.Fprintf(&fnProtos, "%s %s(%s);\n", g.cTypeFor(ret), s.Name, paramList)
		}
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
	g.curLine = 0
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
	out.WriteString("#define LY_ARENA_BLOCK_SIZE (64 * 1024)\n\n")
	out.WriteString("typedef struct ly_arena_block {\n")
	out.WriteString("    struct ly_arena_block* next;\n")
	out.WriteString("    size_t used;\n")
	out.WriteString("    size_t cap;\n")
	out.WriteString("    uint64_t data[];\n")
	out.WriteString("} ly_arena_block;\n\n")
	out.WriteString("static ly_arena_block* ly_arena_head = NULL;\n")
	out.WriteString("static int ly_arena_atexit_set = 0;\n\n")
	out.WriteString("static void ly_arena_free(void) {\n")
	out.WriteString("    ly_arena_block* b = ly_arena_head;\n")
	out.WriteString("    while (b) {\n")
	out.WriteString("        ly_arena_block* next = b->next;\n")
	out.WriteString("        free(b);\n")
	out.WriteString("        b = next;\n")
	out.WriteString("    }\n")
	out.WriteString("    ly_arena_head = NULL;\n")
	out.WriteString("}\n\n")
	out.WriteString("static inline void* ly_arena_alloc(size_t n) {\n")
	out.WriteString("    if (n == 0) n = 1;\n")
	out.WriteString("    if (n > (size_t)-1 - 7) return NULL;\n")
	out.WriteString("    n = (n + 7) & ~(size_t)7;\n")
	out.WriteString("    if (!ly_arena_atexit_set) {\n")
	out.WriteString("        ly_arena_atexit_set = 1;\n")
	out.WriteString("        atexit(ly_arena_free);\n")
	out.WriteString("    }\n")
	out.WriteString("    ly_arena_block* b = ly_arena_head;\n")
	out.WriteString("    if (b && n <= b->cap - b->used) {\n")
	out.WriteString("        void* ptr = (unsigned char*)b->data + b->used;\n")
	out.WriteString("        b->used += n;\n")
	out.WriteString("        return ptr;\n")
	out.WriteString("    }\n")
	out.WriteString("    size_t cap = n > LY_ARENA_BLOCK_SIZE ? n : LY_ARENA_BLOCK_SIZE;\n")
	out.WriteString("    if (cap > (size_t)-1 - sizeof(ly_arena_block)) return NULL;\n")
	out.WriteString("    ly_arena_block* nb = (ly_arena_block*)malloc(sizeof(ly_arena_block) + cap);\n")
	out.WriteString("    if (!nb) return NULL;\n")
	out.WriteString("    nb->used = n;\n")
	out.WriteString("    nb->cap = cap;\n")
	out.WriteString("    if (n > LY_ARENA_BLOCK_SIZE && ly_arena_head) {\n")
	out.WriteString("        nb->next = ly_arena_head->next;\n")
	out.WriteString("        ly_arena_head->next = nb;\n")
	out.WriteString("    } else {\n")
	out.WriteString("        nb->next = ly_arena_head;\n")
	out.WriteString("        ly_arena_head = nb;\n")
	out.WriteString("    }\n")
	out.WriteString("    return nb->data;\n")
	out.WriteString("}\n\n")
	out.WriteString("static inline const char* ly_str_concat(const char* a, const char* b) {\n")
	out.WriteString("    if (!a) a = \"\";\n")
	out.WriteString("    if (!b) b = \"\";\n")
	out.WriteString("    size_t la = strlen(a), lb = strlen(b);\n")
	out.WriteString("    if (lb >= (size_t)-1 || la > (size_t)-1 - lb - 1) return \"\";\n")
	out.WriteString("    char* res = (char*)ly_arena_alloc(la + lb + 1);\n")
	out.WriteString("    if (!res) return \"\";\n")
	out.WriteString("    memcpy(res, a, la);\n")
	out.WriteString("    memcpy(res + la, b, lb + 1);\n")
	out.WriteString("    return res;\n")
	out.WriteString("}\n\n")
	out.WriteString("static inline const char* ly_int_to_str(int64_t n) {\n")
	out.WriteString("    char* buf = (char*)ly_arena_alloc(32);\n")
	out.WriteString("    if (!buf) return \"\";\n")
	out.WriteString("    snprintf(buf, 32, \"%lld\", (long long)n);\n")
	out.WriteString("    return buf;\n")
	out.WriteString("}\n\n")
	out.WriteString("static const char* ly_read_file(const char* path) {\n")
	out.WriteString("    if (!path) return \"\";\n")
	out.WriteString("    FILE* f = fopen(path, \"rb\");\n")
	out.WriteString("    if (!f) return \"\";\n")
	out.WriteString("    if (fseek(f, 0, SEEK_END) != 0) { fclose(f); return \"\"; }\n")
	out.WriteString("    long sz = ftell(f);\n")
	out.WriteString("    if (sz < 0) { fclose(f); return \"\"; }\n")
	out.WriteString("    if (fseek(f, 0, SEEK_SET) != 0) { fclose(f); return \"\"; }\n")
	out.WriteString("    char* buf = (char*)ly_arena_alloc((size_t)sz + 1);\n")
	out.WriteString("    if (!buf) { fclose(f); return \"\"; }\n")
	out.WriteString("    size_t n = fread(buf, 1, (size_t)sz, f);\n")
	out.WriteString("    buf[n] = '\\0';\n")
	out.WriteString("    fclose(f);\n")
	out.WriteString("    return buf;\n")
	out.WriteString("}\n\n")
	out.WriteString("static int64_t ly_write_file(const char* path, const char* text) {\n")
	out.WriteString("    if (!path || !text) return 0;\n")
	out.WriteString("    FILE* f = fopen(path, \"wb\");\n")
	out.WriteString("    if (!f) return 0;\n")
	out.WriteString("    size_t len = strlen(text);\n")
	out.WriteString("    size_t written = fwrite(text, 1, len, f);\n")
	out.WriteString("    fclose(f);\n")
	out.WriteString("    return written == len ? 1 : 0;\n")
	out.WriteString("}\n\n")
	out.WriteString(g.types.String())
	if fnProtos.Len() > 0 {
		out.WriteString(fnProtos.String())
		out.WriteString("\n")
	}
	out.WriteString(g.funcs.String())
	out.WriteString("int main(void) {\n")
	out.WriteString(g.main.String())
	out.WriteString("    return 0;\n}\n")
	return out.String(), nil
}

func (g *Generator) errf(format string, args ...any) error {
	if g.curLine > 0 {
		return fmt.Errorf("line %d: "+format, append([]any{g.curLine}, args...)...)
	}
	return fmt.Errorf(format, args...)
}

func stmtLine(stmt ast.Statement) int {
	switch s := stmt.(type) {
	case *ast.StructStmt:
		return s.Line
	case *ast.FieldAssignStmt:
		return s.Line
	case *ast.LetStmt:
		return s.Line
	case *ast.AssignStmt:
		return s.Line
	case *ast.PrintStmt:
		return s.Line
	case *ast.BlockStmt:
		return s.Line
	case *ast.IfStmt:
		return s.Line
	case *ast.WhileStmt:
		return s.Line
	case *ast.ForStmt:
		return s.Line
	case *ast.FnStmt:
		return s.Line
	case *ast.ExternFnStmt:
		return s.Line
	case *ast.ReturnStmt:
		return s.Line
	case *ast.ExprStmt:
		return s.Line
	case *ast.ImportCStmt:
		return s.Line
	case *ast.IndexAssignStmt:
		return s.Line
	case *ast.BreakStmt:
		return s.Line
	case *ast.ContinueStmt:
		return s.Line
	default:
		return 0
	}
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
	fields := make(map[string]string, len(s.Fields))
	fmt.Fprintf(&g.types, "typedef struct {\n")
	for _, f := range s.Fields {
		ft := f.Type
		if ft == "" {
			ft = "int"
		}
		fields[f.Name] = ft
		fmt.Fprintf(&g.types, "    %s %s;\n", g.cTypeFor(ft), f.Name)
	}
	g.structFields[s.Name] = fields
	fmt.Fprintf(&g.types, "} %s;\n\n", s.Name)
}

func (g *Generator) emitFn(s *ast.FnStmt) error {
	savedVars := g.vars
	savedLine := g.curLine
	g.vars = make(map[string]string)
	g.curLine = s.Line
	defer func() {
		g.vars = savedVars
		g.curLine = savedLine
	}()

	retType := s.ReturnType
	if retType == "" {
		retType = "int"
	}

	var params []string
	for _, p := range s.Params {
		pt := p.Type
		if pt == "" {
			pt = "int"
		}
		g.vars[p.Name] = pt
		params = append(params, g.cTypeFor(pt)+" "+p.Name)
	}
	paramList := "void"
	if len(params) > 0 {
		paramList = strings.Join(params, ", ")
	}

	fmt.Fprintf(&g.funcs, "%s %s(%s) {\n", g.cTypeFor(retType), s.Name, paramList)
	g.depth = 1
	for _, inner := range s.Body.Statements {
		if err := g.emitStmt(&g.funcs, inner); err != nil {
			return err
		}
	}
	if retType == "str" {
		g.funcs.WriteString("    return \"\";\n}\n\n")
	} else if g.structs[retType] {
		fmt.Fprintf(&g.funcs, "    return (%s){0};\n}\n\n", retType)
	} else {
		g.funcs.WriteString("    return 0;\n}\n\n")
	}

	return nil
}

func (g *Generator) emitStmt(buf *strings.Builder, stmt ast.Statement) error {
	prevLine := g.curLine
	if l := stmtLine(stmt); l > 0 {
		g.curLine = l
	}
	defer func() { g.curLine = prevLine }()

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
			return g.errf("cannot assign to undefined variable: %s", s.Name)
		}
		exprC, typ, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		if expectedType != typ {
			return g.errf("type mismatch assigning %s to %s (%s)", typ, s.Name, expectedType)
		}
		fmt.Fprintf(buf, "%s%s = %s;\n", g.indent(), s.Name, exprC)

	case *ast.FieldAssignStmt:
		objType, ok := g.vars[s.Object]
		if !ok || !g.structs[objType] {
			return g.errf("%s is not a struct", s.Object)
		}
		fields, hasFields := g.structFields[objType]
		var expectedType string
		if hasFields {
			var exists bool
			expectedType, exists = fields[s.Field]
			if !exists {
				return g.errf("struct %s has no field %s", objType, s.Field)
			}
		}
		valC, valType, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		if hasFields && expectedType != valType {
			return g.errf("type mismatch assigning %s to %s.%s (%s)", valType, s.Object, s.Field, expectedType)
		}
		fmt.Fprintf(buf, "%s%s.%s = %s;\n", g.indent(), s.Object, s.Field, valC)

	case *ast.IndexAssignStmt:
		if g.vars[s.Name] != "arr" {
			return g.errf("%s is not an array", s.Name)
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
		var fmts []string
		var args []string
		for _, val := range s.Values {
			exprC, typ, err := g.emitExpr(val)
			if err != nil {
				return err
			}
			if typ == "str" {
				fmts = append(fmts, "%s")
				args = append(args, exprC)
			} else {
				fmts = append(fmts, "%lld")
				args = append(args, fmt.Sprintf("(long long)(%s)", exprC))
			}
		}
		if len(fmts) == 0 {
			fmt.Fprintf(buf, "%sprintf(\"\\n\");\n", g.indent())
		} else {
			fmt.Fprintf(buf, "%sprintf(\"%s\\n\", %s);\n", g.indent(), strings.Join(fmts, " "), strings.Join(args, ", "))
		}

	case *ast.ReturnStmt:
		exprC, _, err := g.emitExpr(s.Value)
		if err != nil {
			return err
		}
		fmt.Fprintf(buf, "%sreturn %s;\n", g.indent(), exprC)

	case *ast.BreakStmt:
		fmt.Fprintf(buf, "%sbreak;\n", g.indent())

	case *ast.ContinueStmt:
		fmt.Fprintf(buf, "%scontinue;\n", g.indent())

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
		if s.Post != nil {
			g.loopCounter++
			firstVar := fmt.Sprintf("_ly_first_%d", g.loopCounter)
			fmt.Fprintf(buf, "%sint64_t %s = 1;\n", g.indent(), firstVar)
			fmt.Fprintf(buf, "%swhile (1) {\n", g.indent())
			g.depth++
			fmt.Fprintf(buf, "%sif (!%s) {\n", g.indent(), firstVar)
			g.depth++
			if err := g.emitStmt(buf, s.Post); err != nil {
				return err
			}
			g.depth--
			fmt.Fprintf(buf, "%s}\n", g.indent())
			fmt.Fprintf(buf, "%s%s = 0;\n", g.indent(), firstVar)
			fmt.Fprintf(buf, "%sif (!(%s)) break;\n", g.indent(), stripOuterParens(condC))
		} else {
			fmt.Fprintf(buf, "%swhile (%s) {\n", g.indent(), stripOuterParens(condC))
			g.depth++
		}
		for _, inner := range s.Body.Statements {
			if err := g.emitStmt(buf, inner); err != nil {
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
		return g.errf("unsupported statement: %T", stmt)
	}
	return nil
}

func (g *Generator) emitExpr(expr ast.Expression) (string, string, error) {
	switch e := expr.(type) {
	case *ast.IntExpr:
		return fmt.Sprintf("%d", e.Value), "int", nil

	case *ast.BoolExpr:
		if e.Value {
			return "1", "int", nil
		}
		return "0", "int", nil

	case *ast.StringExpr:
		return fmt.Sprintf("%q", e.Value), "str", nil

	case *ast.IdentExpr:
		typ, ok := g.vars[e.Value]
		if !ok {
			return "", "", g.errf("undefined variable: %s", e.Value)
		}
		return e.Value, typ, nil

	case *ast.StructLitExpr:
		if !g.structs[e.TypeName] {
			return "", "", g.errf("unknown struct type: %s", e.TypeName)
		}
		fields := g.structFields[e.TypeName]
		var inits []string
		for _, f := range e.Fields {
			vc, vt, err := g.emitExpr(f.Value)
			if err != nil {
				return "", "", err
			}
			if fields != nil {
				expected, exists := fields[f.Name]
				if !exists {
					return "", "", g.errf("struct %s has no field %s", e.TypeName, f.Name)
				}
				if expected != vt {
					return "", "", g.errf("type mismatch initializing %s.%s: expected %s, got %s", e.TypeName, f.Name, expected, vt)
				}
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
			return "", "", g.errf("cannot access field %s on non-struct %s", e.Field, leftC)
		}
		fieldType := "int"
		if fields, ok := g.structFields[lType]; ok {
			ft, exists := fields[e.Field]
			if !exists {
				return "", "", g.errf("struct %s has no field %s", lType, e.Field)
			}
			fieldType = ft
		}
		return fmt.Sprintf("%s.%s", leftC, e.Field), fieldType, nil

	case *ast.IndexExpr:
		leftC, lType, err := g.emitExpr(e.Left)
		if err != nil {
			return "", "", err
		}
		if lType != "arr" {
			return "", "", g.errf("cannot index non-array %s", leftC)
		}
		idxC, _, err := g.emitExpr(e.Index)
		if err != nil {
			return "", "", err
		}
		return fmt.Sprintf("%s[%s]", leftC, idxC), "int", nil

	case *ast.CallExpr:
		if e.Function == "read_file" && len(e.Args) == 1 {
			ac, _, err := g.emitExpr(e.Args[0])
			if err != nil {
				return "", "", err
			}
			return fmt.Sprintf("ly_read_file(%s)", ac), "str", nil
		}
		if e.Function == "write_file" && len(e.Args) == 2 {
			pC, _, err := g.emitExpr(e.Args[0])
			if err != nil {
				return "", "", err
			}
			cC, _, err := g.emitExpr(e.Args[1])
			if err != nil {
				return "", "", err
			}
			return fmt.Sprintf("ly_write_file(%s, %s)", pC, cC), "int", nil
		}
		if e.Function == "int_to_str" && len(e.Args) == 1 {
			ac, _, err := g.emitExpr(e.Args[0])
			if err != nil {
				return "", "", err
			}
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
		retType := "int"
		if rt, ok := g.fnReturnTypes[e.Function]; ok && rt != "" {
			retType = rt
		}
		return fmt.Sprintf("%s(%s)", e.Function, strings.Join(argsC, ", ")), retType, nil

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
			return "", "", g.errf("type mismatch: cannot apply %s to %s and %s", e.Operator, lType, rType)
		}
		return fmt.Sprintf("(%s %s %s)", left, e.Operator, right), "int", nil

	default:
		return "", "", g.errf("unsupported expression: %T", expr)
	}
}
