# ADR 0008: Phase 1 bytecode and virtual machine

- Status: Accepted for the first executable vertical slice
- Scope: Straight-line functions, scalar values, named calls, and implicit Void return

## Decision

The first bytecode format is register-based. IR value identifiers are mapped to
function-local integer registers, so the VM does not need to preserve IR
structures or understand source spans. Constants, unary operations, binary
operations, named calls, and return are represented as bytecode instructions.

The VM is hosted under runtime/vm and accepts host functions through an injected
name-to-function map. The compiler and bytecode packages do not import runtime,
stdlib, or framework packages. This keeps print and future host services out of
the compiler core.

Internal calls execute through the VM; unresolved names are dispatched to the
injected host-function map. The initial execution model is synchronous and
single-threaded. Functions return Void only, matching the Phase 1 grammar and IR.

## Deliberately deferred

Branches, loops, multiple basic blocks, explicit return values, closures,
exceptions, memory operations, bytecode serialization/versioning, debugging
metadata, and concurrency are deferred until the language and IR support them.
