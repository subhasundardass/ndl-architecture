# ADR 0007: Phase 1 typed intermediate representation

- Status: Accepted for the first compiler vertical slice
- Scope: Current expression and function subset only

## Decision

The compiler lowers semantically checked AST into a typed, backend-neutral IR
under `compiler/ir`. The IR uses function-local SSA-like value identifiers:
parameters introduce values, each value-producing instruction defines one
new value, and later instructions refer to prior values by ID.

The initial instruction set covers integer, string and boolean constants,
unary and binary operations, and named function calls. A function contains a
single `entry` basic block and an explicit implicit-return terminator. This
single-block shape is sufficient for the current grammar, which has no
conditionals, loops, or explicit returns.

Built-in functions are carried into the IR module as external function
signatures. The IR package does not import the runtime, standard library, or
framework packages. The verifier checks value definition/use order, parameter
and call signatures, operation types, block shape, and terminators.

## Deliberately deferred

Control-flow graphs, phi nodes, explicit return values, closures, aggregate
types, generics, exception edges, memory operations, optimization passes,
bytecode encoding, and target-specific instructions are not part of this
bootstrap IR. Add them only alongside corresponding language semantics and
tests.
