package diagnostics

import "github.com/ndl/nodra-definition-language/compiler/source"

type Severity uint8
const ( Error Severity = iota; Warning )

type Diagnostic struct {
	Code string
	Severity Severity
	Message string
	Span source.Span
	Notes []string
}

func NewError(code, message string, span source.Span) Diagnostic {
	return Diagnostic{Code:code, Severity:Error, Message:message, Span:span}
}
