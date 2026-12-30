package ast

type Node interface{}
type Statement interface{ Node }
type Expression interface{ Node }

type Program struct {
	Statements []Statement
}

type Param struct {
	Name string
	Type string // "int" (default) or "str"
}

type StructStmt struct {
	Name   string
	Fields []Param
	Line   int
}

type StructFieldInit struct {
	Name  string
	Value Expression
}

type StructLitExpr struct {
	TypeName string
	Fields   []StructFieldInit
}

type FieldExpr struct {
	Left  Expression
	Field string
}

type FieldAssignStmt struct {
	Object string
	Field  string
	Value  Expression
	Line   int
}

type LetStmt struct {
	Name  string
	Value Expression
	Line  int
}

type AssignStmt struct {
	Name  string
	Value Expression
	Line  int
}

type PrintStmt struct {
	Values []Expression
	Line   int
}

type BlockStmt struct {
	Statements []Statement
	Line       int
}

type IfStmt struct {
	Condition   Expression
	Consequence *BlockStmt
	Alternative *BlockStmt
	Line        int
}

type WhileStmt struct {
	Condition Expression
	Body      *BlockStmt
	Line      int
}

type FnStmt struct {
	Name       string
	Params     []Param
	ReturnType string // "int" (default), "str", or struct name
	Body       *BlockStmt
	Line       int
}

type ExternFnStmt struct {
	Name       string
	Params     []Param
	ReturnType string // "int" (default), "str", or struct name
	Line       int
}

type ReturnStmt struct {
	Value Expression
	Line  int
}

type ExprStmt struct {
	Expr Expression
	Line int
}

type ImportCStmt struct {
	Header string
	Line   int
}

type IndexAssignStmt struct {
	Name  string
	Index Expression
	Value Expression
	Line  int
}

type BreakStmt struct {
	Line int
}

type ContinueStmt struct {
	Line int
}

type IdentExpr struct {
	Value string
}

type IntExpr struct {
	Value int64
}

type BoolExpr struct {
	Value bool
}

type StringExpr struct {
	Value string
}

type ArrayExpr struct {
	Elements []Expression
}

type IndexExpr struct {
	Left  Expression
	Index Expression
}

type PrefixExpr struct {
	Operator string
	Right    Expression
}

type InfixExpr struct {
	Left     Expression
	Operator string
	Right    Expression
}

type CallExpr struct {
	Function string
	Args     []Expression
}

type ForStmt struct {
	Init      Statement
	Condition Expression
	Post      Statement
	Body      *BlockStmt
	Line      int
}
