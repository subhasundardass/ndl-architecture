package ast

import "github.com/ndl/nodra-definition-language/compiler/source"

type Node interface { GetSpan() source.Span }
type BaseNode struct { Span source.Span }
func (n BaseNode) GetSpan() source.Span { return n.Span }

type Program struct { BaseNode; Functions []*FunctionDecl }
