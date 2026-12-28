# Optional Framework Architecture

Frameworks are reusable NDL libraries and runtime integrations. They are not compiler prerequisites.

## Enterprise Framework
Expected capabilities may include:
- `entity`, `doctype`, explicit `table` mappings and relations;
- services, commands, queries and events;
- forms, fields, keyboard-first relation popups and grids;
- workflows, permissions, audit and reports;
- physical database migrations and persistence adapters.

The framework must distinguish business document behavior from physical storage. It must not require a universal generic document table. A DocType may map to one or more explicit physical tables or a framework-defined physical schema.

## Module communication
- Typed service calls for in-process operations.
- Commands for requests to change state.
- Queries for read-only retrieval.
- Events for facts that have occurred.
- Public contracts are explicit and versioned.
- Avoid circular module dependencies.
- Share transaction context only when operations participate in the same database transaction.
- Use an outbox for reliable event publication.
- For remote or cross-database workflows, use idempotency and compensating actions.

## Web Framework
Owns HTTP server integration, routing, middleware, request/response types and web conventions. It must use standard library/runtime APIs and must not modify core language semantics.

## Desktop Framework
Owns desktop host integration, application lifecycle and platform adapters. UI technology is an implementation choice, not a language-level requirement.

## Framework independence test
The compiler and runtime core test suites must run with framework packages excluded.
