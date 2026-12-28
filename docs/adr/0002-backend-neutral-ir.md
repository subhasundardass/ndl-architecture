# ADR 0002: Backend-neutral NDL IR

Status: Accepted

The compiler frontend lowers checked programs into NDL IR. Backends consume verified IR. This keeps syntax and semantic analysis independent of bytecode, LLVM and WebAssembly implementation details.
