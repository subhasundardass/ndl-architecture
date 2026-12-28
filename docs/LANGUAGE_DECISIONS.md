# Language Decisions

## Fixed

| Area | Decision |
|---|---|
| Name | Nodra Definition Language |
| Abbreviation | NDL |
| Source extension | `.ndl` |
| Language category | General-purpose compiled language |
| Initial compiler implementation | Go |
| Initial repository organization | One Go module |
| Compiler architecture | Frontend → semantic model → NDL IR → backend |
| First execution target | Bytecode VM |
| Native backend | LLVM is the initial candidate, not a language requirement |
| WebAssembly | Later target |
| Frameworks | Optional and outside language core |
| Enterprise persistence | Physical tables; no generic document storage engine |

## Not yet frozen — do not silently decide

1. Exact syntax and grammar.
2. Memory management: tracing GC, ownership/borrowing, reference counting or a hybrid.
3. Nullability and optional type semantics.
4. Type inference boundaries and explicit annotations.
5. Generics implementation and monomorphization strategy.
6. Interface/trait dispatch and coherence rules.
7. Error model: typed result values, exceptions, propagation syntax or combination.
8. Async/await and concurrency semantics.
9. Module/package visibility and version compatibility rules.
10. ABI, FFI and native runtime layout.
11. Whether macros, metaprogramming or compile-time evaluation are required.
12. Exact standard-library API design.

## Decision process

For each unresolved item:
- write a short proposal with alternatives;
- identify consequences for syntax, type checking, runtime, ABI and tooling;
- provide examples and edge cases;
- add a decision record under `docs/adr/`;
- only then implement it.

Do not allow a framework requirement to force a core language feature unless that feature is independently useful for general-purpose programming.
