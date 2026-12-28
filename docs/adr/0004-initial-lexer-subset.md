# ADR 0004: Initial lexer implementation subset

- Status: Accepted for the first compiler milestone; provisional language surface
- Scope: Lexer implementation only

## Context

The language decisions document leaves the complete grammar and exact syntax
open. The first vertical slice nevertheless needs a small, testable lexical
foundation.

## Decision

The initial lexer recognizes Unicode letter/underscore identifiers, decimal
digit sequences, double-quoted strings, whitespace, grouping delimiters,
comma/colon/semicolon/dot punctuation, arithmetic and comparison operators,
logical `&&` and `||`, and the `->` token.

String escapes supported by this implementation are `\\n`, `\\r`, `\\t`,
`\\"` and `\\\\`. Unsupported escapes, unterminated strings, newlines in
strings, and unknown characters produce structured lexical diagnostics.

Tokenization does not assign keyword status. Words such as `let`, `fn`, and
`return` remain identifiers until the language grammar is approved.

## Consequences

- Tokens carry their original lexeme, decoded string value where applicable,
  and a half-open source span.
- Offsets are UTF-8 byte offsets; line and column are one-based, with columns
  counting Unicode code points.
- This ADR defines the current implementation boundary, not a complete or
  permanently frozen NDL grammar. Any syntax expansion must update the language
  specification and an ADR before implementation.
