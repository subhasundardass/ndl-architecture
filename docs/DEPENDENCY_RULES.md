# Dependency Rules

## Allowed dependency direction

```text
cmd -> compiler / runtime / tooling / packages
tooling -> compiler APIs
compiler/backend -> compiler IR and diagnostics
compiler/frontend -> source, token, AST, types, diagnostics
runtime -> runtime internals and standard library host support
stdlib -> language/runtime public contracts
frameworks -> stdlib + runtime public APIs
applications -> frameworks and stdlib
```

## Forbidden dependencies

- `compiler/` must never import `frameworks/`.
- `runtime/` core must never import `frameworks/`.
- `compiler/lexer` must not depend on parser, semantic analysis or backends.
- `compiler/parser` must not type-check or emit bytecode.
- `compiler/ir` must not depend on a concrete backend.
- `compiler/optimizer` must operate on IR contracts, not AST syntax.
- Enterprise framework must not be a prerequisite for `ndl run` or ordinary programs.
- Framework UI definitions must not hard-code React as part of NDL language semantics.
- The language specification must not require a particular database engine.

## Import policy

Use narrow package APIs. Avoid package-level global registries and hidden initialization. Avoid cyclic imports. If two packages need shared types, move the stable abstraction to the lower-level package that owns the concept.

## Enforcement

Add architecture tests once package boundaries exist. In code review, reject dependencies that violate this document even if they make a short-term feature easier.
