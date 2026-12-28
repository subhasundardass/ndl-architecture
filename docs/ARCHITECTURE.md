# NDL Architecture

## 1. Product definition

NDL is a general-purpose compiled language. It must be useful for command-line tools, libraries, services, desktop software, systems utilities and enterprise applications. Enterprise application development is an important use case, not the definition of the language.

## 2. Layer model

```text
Applications written in NDL
        |
Optional frameworks (Enterprise / Web / Desktop)
        |
NDL standard library and runtime
        |
NDL compiler and intermediate representation
        |
Operating system / target platform
```

The compiler is a build-time tool. The runtime is the execution support linked or packaged with a program. Frameworks are optional libraries and conventions.

## 3. Compiler pipeline

```text
.ndl files
  -> source loading
  -> lexing
  -> parsing
  -> AST
  -> name resolution and semantic analysis
  -> type checking
  -> NDL IR construction
  -> IR verification
  -> optimization
  -> backend
       -> bytecode (first implementation)
       -> native (LLVM candidate)
       -> WebAssembly (later)
  -> executable / package
```

Each stage has a narrow input/output contract. Diagnostics retain source spans so errors can point to the original file and location. The parser should not perform type checking. The frontend should not emit machine instructions.

## 4. Representations

- **Source text:** exact user-authored content and source positions.
- **Tokens:** lexical units with kind, lexeme/value and span.
- **AST:** syntax-shaped tree used by parser and frontend tooling.
- **Semantic model:** resolved symbols, scopes, types and declarations.
- **NDL IR:** typed, explicit, backend-neutral representation used for verification and optimization.
- **Bytecode:** VM instruction stream and constant/type metadata.
- **Native/WASM output:** target-specific artifacts.

Do not reuse the AST as the optimizer's long-term IR. Syntax and executable semantics have different needs.

## 5. Runtime model

The initial runtime is a bytecode VM. It provides execution, value representation, calls, errors and basic host integration. The exact memory model is not yet frozen. Do not implement unsafe pointer semantics or promise deterministic destruction until the language design settles ownership and lifetime rules.

## 6. Framework model

Frameworks live outside the language core:
- Enterprise: declarative business models, physical persistence mappings, forms, grids, relation popups, workflows, permissions, reports and application services.
- Web: HTTP routing, middleware, request/response handling and web application conventions.
- Desktop: desktop application integration and platform adapters.

A framework can define additional declarative file conventions or annotations, but these must be optional and must not change the meaning of ordinary NDL programs.

## 7. Enterprise data concepts

- `struct`: value-oriented general-purpose data structure.
- `entity`: domain concept with stable identity and relationships.
- `doctype`: framework-managed business document with lifecycle and application behavior.
- `table`: explicit physical persistence mapping or technical table definition.
- `service`: named operations/use-case boundary.

These are conceptual commitments. Exact grammar and runtime behavior must be specified before implementation. A DocType is not a synonym for a generic row in a universal document table. Physical storage is explicit or generated as physical tables.

## 8. Module communication

Within one process, modules may call published typed service interfaces. Commands represent requested work; queries are read-only requests; events communicate facts that have occurred. Avoid circular module dependencies. Use explicit contracts and versioning. When multiple modules share one database transaction, pass an explicit transaction context. For asynchronous event delivery, use a durable outbox. Cross-database workflows require idempotency and compensation; do not claim distributed ACID transactions.

## 9. Error handling

Compiler errors are structured diagnostics with code, severity, message, source span and optional notes. Runtime errors are values or runtime failures according to the eventual language specification. Do not conflate user-facing diagnostics with Go implementation errors.

## 10. Compatibility and evolution

The language specification is normative. The compiler implementation must conform to it. Changes to syntax, type behavior, ABI, bytecode or standard library APIs require compatibility notes and tests. Version the language and package metadata independently where appropriate.
