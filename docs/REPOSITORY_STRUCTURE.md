# Repository Structure and File Responsibilities

This document is the canonical map of the repository. Folder READMEs explain each directory. This index explains every planned source/configuration file in the baseline tree.

## Root files

| Path | Responsibility |
|---|---|
| `README.md` | Project introduction, principles and entry points. |
| `go.mod` | Single initial Go module declaration. |
| `.gitignore` | Excludes build artifacts, local secrets and editor state. |
| `Makefile` | Common development commands; keep targets simple. |
| `LICENSE` | Project licensing decision; replace placeholder before release. |
| `CONTRIBUTING.md` | Contribution rules, tests and architecture guardrails. |

## Command-line programs

| Path | Responsibility |
|---|---|
| `cmd/ndl/main.go` | Main user CLI dispatcher (`ndl run`, `ndl build`, `ndl test`, etc.). |
| `cmd/ndlc/main.go` | Direct compiler entry point; useful for scripts and build systems. |
| `cmd/ndlfmt/main.go` | Formatter CLI entry point. |

## Compiler frontend

| Path | Responsibility |
|---|---|
| `compiler/source/source.go` | Source file abstraction, file identity and source text. |
| `compiler/source/span.go` | Byte/rune offsets and line/column source spans. |
| `compiler/diagnostics/diagnostic.go` | Structured diagnostic model. |
| `compiler/diagnostics/renderer.go` | Human-readable diagnostic rendering. |
| `compiler/token/token.go` | Token kinds and token representation. |
| `compiler/lexer/lexer.go` | Converts source characters into tokens. |
| `compiler/lexer/lexer_test.go` | Lexer unit tests. |
| `compiler/ast/node.go` | AST node interfaces and common metadata. |
| `compiler/ast/expr.go` | Expression node definitions. |
| `compiler/ast/stmt.go` | Statement node definitions. |
| `compiler/ast/decl.go` | Declaration node definitions. |
| `compiler/parser/parser.go` | Parses tokens into AST. |
| `compiler/parser/parser_test.go` | Parser tests, including malformed syntax. |
| `compiler/types/type.go` | Type representation and type identity. |
| `compiler/types/builtin.go` | Built-in type definitions. |
| `compiler/semantic/analyzer.go` | Semantic analysis orchestration. |
| `compiler/semantic/scope.go` | Lexical scopes and symbol lookup. |
| `compiler/semantic/symbol.go` | Symbol and declaration binding model. |
| `compiler/semantic/resolver.go` | Name and module resolution within a compilation unit. |
| `compiler/semantic/checker.go` | Type and semantic rule checking. |
| `compiler/semantic/checker_test.go` | Semantic/type-checker tests. |

## Compiler middle end

| Path | Responsibility |
|---|---|
| `compiler/ir/module.go` | IR module and function collection. |
| `compiler/ir/value.go` | Typed IR values and identifiers. |
| `compiler/ir/instruction.go` | IR instruction definitions. |
| `compiler/ir/block.go` | Basic blocks and control-flow edges. |
| `compiler/ir/builder.go` | AST/semantic model to IR construction helpers. |
| `compiler/ir/verify.go` | IR invariants and verifier. |
| `compiler/optimizer/pass.go` | Optimization pass interface. |
| `compiler/optimizer/pipeline.go` | Ordered optimization pipeline. |
| `compiler/optimizer/constant_fold.go` | Constant folding pass. |
| `compiler/optimizer/dead_code.go` | Dead-code elimination pass. |

## Compiler backends

| Path | Responsibility |
|---|---|
| `compiler/backend/backend.go` | Backend contract and target options. |
| `compiler/backend/bytecode/compiler.go` | Lowers NDL IR to bytecode. |
| `compiler/backend/bytecode/instruction.go` | Bytecode instruction set. |
| `compiler/backend/bytecode/module.go` | Bytecode module format/model. |
| `compiler/backend/llvm/compiler.go` | Future LLVM lowering adapter; do not make it a core dependency. |
| `compiler/backend/wasm/compiler.go` | Future WebAssembly lowering adapter. |

## Runtime

| Path | Responsibility |
|---|---|
| `runtime/execution/engine.go` | Execution engine interface and orchestration. |
| `runtime/execution/value.go` | Runtime value representation. |
| `runtime/memory/allocator.go` | Allocation abstraction; exact strategy waits for memory-model decision. |
| `runtime/concurrency/task.go` | Task abstraction. |
| `runtime/concurrency/sync.go` | Synchronization primitives/adapters. |
| `runtime/scheduler/scheduler.go` | Scheduling policy and task execution. |
| `runtime/native/abi.go` | Native calling-convention and host ABI boundary. |

## Standard library

| Path | Responsibility |
|---|---|
| `stdlib/core/core.ndl` | Core language-level APIs, if implemented in NDL. |
| `stdlib/collections/collections.ndl` | Collection API surface. |
| `stdlib/strings/strings.ndl` | String API surface. |
| `stdlib/math/math.ndl` | Numeric/math API surface. |
| `stdlib/time/time.ndl` | Time and duration API surface. |
| `stdlib/io/io.ndl` | Stream and basic I/O API surface. |
| `stdlib/filesystem/filesystem.ndl` | Filesystem API surface. |
| `stdlib/networking/networking.ndl` | Networking API surface. |
| `stdlib/encoding/encoding.ndl` | Encoding/serialization API surface. |
| `stdlib/testing/testing.ndl` | Test assertion and test API surface. |

## Package management

| Path | Responsibility |
|---|---|
| `packages/manifest/manifest.go` | Package manifest model and validation. |
| `packages/resolver/resolver.go` | Resolves imports and dependency versions. |
| `packages/registry/client.go` | Registry transport abstraction; optional until registry exists. |
| `packages/lockfile/lockfile.go` | Reproducible dependency lock representation. |

## Tooling

| Path | Responsibility |
|---|---|
| `tooling/lsp/server.go` | Language Server Protocol server. |
| `tooling/lsp/diagnostics.go` | Editor diagnostic publication. |
| `tooling/debugger/session.go` | Debugger session abstraction. |
| `tooling/formatter/formatter.go` | AST-aware source formatter. |
| `tooling/tester/runner.go` | Test discovery and execution. |

## Optional frameworks

| Path | Responsibility |
|---|---|
| `frameworks/enterprise/README.md` | Enterprise framework scope and boundaries. |
| `frameworks/enterprise/schema/doctype.ndl` | Example/specification location for DocType declarations. |
| `frameworks/enterprise/forms/README.md` | Form definition and rendering contract. |
| `frameworks/enterprise/grids/README.md` | Grid models and editing behavior. |
| `frameworks/enterprise/workflows/README.md` | State transitions and workflow execution. |
| `frameworks/enterprise/services/README.md` | Application service contracts. |
| `frameworks/web/README.md` | Optional web framework boundary. |
| `frameworks/desktop/README.md` | Optional desktop framework boundary. |

## Examples and tests

| Path | Responsibility |
|---|---|
| `examples/hello/main.ndl` | Minimal executable program. |
| `examples/functions/main.ndl` | Function and parameter example. |
| `examples/modules/` | Import/export and package examples. |
| `examples/enterprise/` | Optional framework example; must not be needed for core tests. |
| `tests/fixtures/` | Reusable source files and expected diagnostics. |
| `tests/integration/compiler_test.go` | End-to-end compile tests. |
| `tests/integration/runtime_test.go` | End-to-end execution tests. |
| `tests/conformance/` | Language specification conformance cases. |

## Documentation

| Path | Responsibility |
|---|---|
| `docs/ARCHITECTURE.md` | Overall system design. |
| `docs/REPOSITORY_STRUCTURE.md` | This file; directory and file index. |
| `docs/DEPENDENCY_RULES.md` | Allowed dependency direction. |
| `docs/LANGUAGE_DECISIONS.md` | Fixed decisions and unresolved language choices. |
| `docs/IMPLEMENTATION_ROADMAP.md` | Milestones and exit criteria. |
| `docs/COMPILER_PIPELINE.md` | Compiler stage contracts. |
| `docs/IR_DESIGN.md` | Backend-neutral IR requirements. |
| `docs/FRAMEWORK_ARCHITECTURE.md` | Optional framework model. |
| `docs/TESTING_STRATEGY.md` | Unit, integration and conformance testing. |
| `docs/CONTRIBUTION_GUIDE.md` | Detailed engineering workflow. |
| `docs/adr/0001-single-go-module.md` | Decision record: one Go module initially. |
| `docs/adr/0002-backend-neutral-ir.md` | Decision record: explicit NDL IR. |
| `docs/adr/0003-frameworks-are-optional.md` | Decision record: optional frameworks. |
