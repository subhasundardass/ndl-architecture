package ast

type Expr interface { Node }
type IdentifierExpr struct { BaseNode; Name string }
type IntegerExpr struct { BaseNode; Value string }
type StringExpr struct { BaseNode; Value string }
type BoolExpr struct { BaseNode; Value bool }
type UnaryExpr struct { BaseNode; Operator string; Right Expr }
type BinaryExpr struct { BaseNode; Left Expr; Operator string; Right Expr }
type CallExpr struct { BaseNode; Callee Expr; Arguments []Expr }
