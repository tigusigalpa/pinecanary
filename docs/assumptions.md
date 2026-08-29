# Assumptions

- Milestone 2 uses an in-process deadline scanner. For a single-binary SQLite deployment this is sufficient; multi-process coordination is intentionally out of scope.
- Decimal exponent notation is explicitly rejected. This keeps the emitted Pine contract compact and the canonical grammar unambiguous.
- The configured default profile is exact-only: raw formatting is ignored, while a changed numeric value or metric key set is `metric_drift`.
- A project directory was provided empty, so the implementation starts from a fresh Go module rather than modifying an existing upstream checkout.
