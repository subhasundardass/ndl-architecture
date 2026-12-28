package source

// Position identifies a location in source text. Offset is a zero-based byte
// offset; Line and Column are one-based and count Unicode code points.
type Position struct {
	Offset int
	Line   int
	Column int
}

// Span is a half-open source range [Start, End).
type Span struct {
	Start Position
	End   Position
}

func (s Span) IsZero() bool { return s.Start == (Position{}) && s.End == (Position{}) }
