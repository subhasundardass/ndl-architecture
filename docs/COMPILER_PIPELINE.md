# Compiler Pipeline Contracts

1. **Source loading:** accepts paths or in-memory source; returns source objects and I/O diagnostics.
2. **Lexing:** source → token stream; preserves spans; reports invalid characters and malformed literals.
3. **Parsing:** token stream → AST; reports syntax errors and may recover to continue diagnostics.
4. **Name resolution:** binds identifiers to declarations and modules.
5. **Semantic analysis/type checking:** validates declarations, types, control flow and language rules.
6. **IR lowering:** converts checked program semantics into typed NDL IR.
7. **IR verification:** rejects malformed control flow, invalid types and broken invariants before optimization/backend.
8. **Optimization:** applies independent, testable IR passes.
9. **Backend:** translates verified IR into bytecode/native/WASM target artifacts.
10. **Packaging/linking:** assembles modules, runtime requirements and metadata into the requested output.

All stages return structured diagnostics. Avoid panics for user-authored invalid source. Internal invariant failures may be treated as compiler bugs, but should include enough context to debug.
