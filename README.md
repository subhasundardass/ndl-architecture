# Nodra Definition Language (NDL)

**Official name:** Nodra Definition Language  
**Abbreviation:** NDL  
**Source extension:** `.ndl`  
**Initial implementation language:** Go  
**Repository status:** Architecture baseline — implementation has not yet been committed by this document.

NDL is a general-purpose, statically typed compiled programming language intended for ordinary software as well as complex enterprise applications. Its enterprise capabilities are delivered by an optional framework, not built into the mandatory language runtime.

## Non-negotiable architecture rules

1. A normal NDL program must compile and run without the Enterprise Framework.
2. The language core must not import or depend on `frameworks/`.
3. Frameworks may depend on the language runtime and standard library; the reverse is forbidden.
4. `struct`, `entity`, `doctype`, `table`, and `service` must have separate, documented semantics.
5. Do not introduce a generic document table or generic document-storage execution path.
6. Keep one Go module initially. Preserve package boundaries without splitting modules prematurely.
7. Keep the source language specification independent of React, a database vendor, LLVM, or a particular operating system.
8. Compiler phases communicate through explicit data structures and diagnostics.
9. Backend-specific logic belongs under `compiler/backend/` or the corresponding runtime adapter, never in the parser.
10. Do not implement speculative features merely because a directory exists. Directories describe intended boundaries, not a demand to build everything at once.

## Repository map

- `cmd/`: user-facing command-line programs.
- `compiler/`: source frontend, semantic analysis, IR, optimization and code generation.
- `runtime/`: execution engines and runtime services required by compiled programs.
- `stdlib/`: language-provided APIs.
- `packages/`: package resolution and registry integration.
- `tooling/`: editor, formatter, debugger and test tooling.
- `frameworks/`: optional application frameworks.
- `examples/`: small, runnable language examples.
- `tests/`: cross-package and end-to-end tests.
- `docs/`: normative language and architecture documentation.

## Current implementation policy

The first milestone is a small but complete vertical slice: `.ndl` source → lexer → parser → AST → basic type checking → bytecode → VM execution. Add language features only when they can be specified, tested and diagnosed end-to-end.

The directory tree is a target architecture. It does not imply that every package is already implemented.

See:
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)
- [`docs/REPOSITORY_STRUCTURE.md`](docs/REPOSITORY_STRUCTURE.md)
- [`docs/DEPENDENCY_RULES.md`](docs/DEPENDENCY_RULES.md)
- [`docs/IMPLEMENTATION_ROADMAP.md`](docs/IMPLEMENTATION_ROADMAP.md)
- [`docs/LANGUAGE_DECISIONS.md`](docs/LANGUAGE_DECISIONS.md)

- [`docs/DIRECTORY_TREE.md`](docs/DIRECTORY_TREE.md)
