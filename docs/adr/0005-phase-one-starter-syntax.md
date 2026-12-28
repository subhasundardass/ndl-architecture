# ADR 0005: Phase 1 starter syntax

- Status: Accepted
- Scope: First executable compiler vertical slice only

## Decision

The initial executable subset uses function declarations, brace-delimited
blocks, `let` local declarations, expression statements, semicolon
terminators, integer/string/boolean literals, identifiers, unary operators,
binary operators, and function calls.

The approved examples are:

```ndl
fn main() {
    let message = "Hello, NDL";
    print(message);
}
```

```ndl
fn main() {
    let total = 10 + 20 * 3;
    print(total);
}
```

Local variables may include an optional type annotation after a colon.
Function parameters may be declared as `name: Type`; return types and return
statements are intentionally deferred until their type and runtime semantics
are specified.

## Consequences

This is a deliberately small starter grammar, not a complete language
specification. The parser builds syntax nodes only. Name resolution, type
checking, IR and execution remain independent stages. Built-in function
availability and the exact behavior of `print` will be defined by the
standard-library/runtime implementation.
