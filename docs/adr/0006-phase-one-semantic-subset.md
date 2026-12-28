# ADR 0006: Phase 1 semantic-analysis subset

- Status: Accepted for the initial compiler vertical slice
- Scope: Semantic analyzer implementation only; not a complete language type specification

## Decision

The first semantic analyzer is a separate compiler phase after parsing. It
collects function declarations before checking bodies, resolves local names
through lexical scopes, validates function calls, and checks expression and
assignment types.

The provisional built-in scalar types are `Int`, `String`, and `Bool`.
Functions in this syntax subset have an implicit `Void` result because return
statements and return annotations are deferred. Parameters require explicit
annotations in this semantic subset. Local variables infer their type from
their initializer unless an annotation is supplied.

The initial operator rules are:
- integer arithmetic: `+`, `-`, `*`, `/`, `%`;
- integer comparisons: `<`, `<=`, `>`, `>=`;
- equality: `==`, `!=` for equal operand types;
- boolean logic: `&&`, `||`;
- unary minus for `Int`; unary `!` for `Bool`.

The analyzer receives built-in function signatures through an explicit
configuration. This keeps standard-library/runtime declarations outside the
compiler core and avoids hard-coding `print` semantics into the parser or
semantic package. A future standard-library integration may inject the
appropriate overloads.

## Deliberately not decided

These rules are only a compiler bootstrap subset. They do not settle the
language-wide type names, inference rules, numeric model, overload policy,
function return semantics, generic functions, nullable types, coercions,
user-defined types, or error model. Those require separate language proposals
and decision records before expansion.
