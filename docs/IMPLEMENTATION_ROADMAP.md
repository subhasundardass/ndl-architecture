# Implementation Roadmap

## Phase 0 — Repository and specification foundation
- Create the repository and root files.
- Agree on syntax and core type model incrementally.
- Establish diagnostics and source spans.
- Add architecture/dependency tests when feasible.

**Exit:** a documented minimal language subset and a buildable Go module.

## Phase 1 — Vertical compiler slice
- Source loading, lexer, parser and AST.
- Integer/string/bool literals, variable declarations, arithmetic and function calls.
- Basic static type checker.
- Minimal NDL IR and verifier.
- Bytecode generation and VM execution.
- `ndl run` and `ndlc build` for the supported subset.

**Exit:** hello-world and function examples compile and execute; invalid programs produce source-located diagnostics.

## Phase 2 — Core language completeness
- Structs, enums, modules, imports and exports.
- Control flow, collections and standard library foundations.
- Better type inference and generics after specification.
- Test runner and formatter.

**Exit:** small multi-file programs can be built, tested and formatted.

## Phase 3 — Runtime and developer experience
- Runtime error model, stack traces and debug metadata.
- LSP diagnostics, completion and navigation.
- Debugger protocol.
- Package manifests and lockfile.

**Exit:** practical developer workflow for non-trivial projects.

## Phase 4 — Native compilation
- Freeze enough ABI and runtime contracts.
- Implement LLVM backend adapter.
- Link runtime support and produce native artifacts.
- Validate target-specific behavior.

**Exit:** representative programs compile and run natively on supported targets.

## Phase 5 — Optional frameworks
- Enterprise framework as a separate package.
- Web framework and Desktop framework only when justified.
- Typed service contracts and module communication.
- Enterprise forms, keyboard-first relation popups, grids and workflows.

**Exit:** framework-free programs remain buildable and tests prove the separation.

## Phase 6 — Additional targets and ecosystem
- WebAssembly backend.
- Package registry and publishing.
- Compatibility policy and stable releases.

Do not start with the package registry, IDE, all frameworks or multiple native targets before the vertical compiler slice works.
