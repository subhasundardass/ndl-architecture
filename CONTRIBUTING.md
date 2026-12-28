# Contributing

- Read `docs/ARCHITECTURE.md`, `docs/DEPENDENCY_RULES.md` and the relevant folder README before changing a subsystem.
- Keep pull requests focused on one compiler phase or framework capability.
- Add tests for successful behavior, invalid input and diagnostic positions.
- Run `gofmt`, `go vet ./...` and `go test ./...`.
- Do not add dependencies without explaining why the standard library or an existing package is insufficient.
- Do not make language syntax changes without updating the language specification, examples and compatibility notes.
- Do not add framework imports to compiler core or runtime core.
- Avoid premature plugin systems, distributed services and multiple Go modules.
