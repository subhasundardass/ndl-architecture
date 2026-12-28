package ast

type Stmt interface { Node }
type BlockStmt struct { BaseNode; Statements []Stmt }
type LetStmt struct { BaseNode; Name string; TypeName string; Value Expr }
type ExprStmt struct { BaseNode; Expression Expr }
