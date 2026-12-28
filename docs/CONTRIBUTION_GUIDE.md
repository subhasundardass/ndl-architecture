# Engineering Contribution Guide

1. Identify the owning subsystem before editing.
2. Read its README and relevant architecture document.
3. Change one layer at a time; pass structured data between layers.
4. Add tests for normal, boundary and invalid cases.
5. Update docs whenever observable language behavior changes.
6. Keep public APIs small and explicit.
7. Avoid unnecessary abstractions and speculative extensibility.
8. Never add framework imports to core.
9. Do not change unresolved language decisions implicitly.
10. Include rationale, tests and compatibility impact in pull requests.
