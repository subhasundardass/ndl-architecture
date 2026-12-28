package ast

type FunctionDecl struct {
	BaseNode
	Name string
	Parameters []Parameter
	Body *BlockStmt
}
type Parameter struct { Name string; TypeName string }
