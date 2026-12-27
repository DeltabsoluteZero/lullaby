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
	Fields []string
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
}

type LetStmt struct {
	Name  string
	Value Expression
}

type AssignStmt struct {
	Name  string
	Value Expression
}

type PrintStmt struct {
	Value Expression
}

type BlockStmt struct {
	Statements []Statement
}

type IfStmt struct {
	Condition   Expression
	Consequence *BlockStmt
	Alternative *BlockStmt
}

type WhileStmt struct {
	Condition Expression
	Body      *BlockStmt
}

type FnStmt struct {
	Name   string
	Params []Param
	Body   *BlockStmt
}

type ExternFnStmt struct {
	Name   string
	Params []Param
}

type ReturnStmt struct {
	Value Expression
}

type ExprStmt struct {
	Expr Expression
}

type ImportCStmt struct {
	Header string
}

type IndexAssignStmt struct {
	Name  string
	Index Expression
	Value Expression
}

type IdentExpr struct {
	Value string
}

type IntExpr struct {
	Value int64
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
}
