# Testing Strategy

## Compiler unit tests
- Lexer token sequences and source spans.
- Parser AST shape and syntax recovery.
- Semantic rules and exact diagnostic codes.
- IR construction and verifier invariants.
- Each optimizer pass with before/after IR fixtures.
- Backend instruction selection and encoding.

## Runtime tests
- Value operations, calls, control flow and errors.
- Deterministic tests for scheduler behavior where possible.
- Host interaction tests behind interfaces.

## Integration tests
Compile and execute `.ndl` fixtures through the public CLI/API. Test successful programs and invalid programs. Assert exit status, output and diagnostic locations.

## Conformance tests
Each language specification rule should have at least one positive and one negative test where practical. Keep fixtures independent of implementation internals.

## Framework tests
Test frameworks separately. Core language CI must not require a database, browser or enterprise framework.
