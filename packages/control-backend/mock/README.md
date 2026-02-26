# Mock Control Backend Storage

Deterministic in-memory storage primitives for backend-agnostic runtime development.

- No external services or network dependencies.
- Fixture-first loading for repeatable tests.
- Shared seeds from `packages/test-fixtures` for clean-state test setup.
- Stable snapshot ordering for predictable assertions.
- Query helpers enforce org/network scope filtering.
- Mutation helpers support idempotent active-port updates and lease renewals.
