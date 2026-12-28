# NDL Intermediate Representation

## Purpose
NDL IR is the stable boundary between language-specific semantics and target-specific code generation. It allows optimization and multiple backends without coupling the parser to machine details.

## Minimum concepts
- Module and symbol references.
- Function signatures and typed parameters.
- Basic blocks and explicit terminators.
- Typed values and constants.
- Loads/stores or equivalent explicit memory operations once memory semantics are decided.
- Calls, branches, returns and error/control-flow operations.
- Source-origin metadata for diagnostics and debugging.

## Invariants
- Every value has a known type.
- Every block has a valid terminator.
- Branch targets belong to the same function.
- Symbols resolve or are explicitly marked external.
- Backend-independent semantics are explicit.
- No framework-specific concepts appear in core IR.

## Evolution
Start with a small IR sufficient for the vertical slice. Add instructions only with tests and documented semantics. Avoid designing a large speculative IR before the language subset exists.
