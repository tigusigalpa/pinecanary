# Assumptions

- Milestone 1 pairs observations immediately after both sides arrive. Grace deadlines, missing and late revisions are intentionally deferred to Milestone 2.
- Decimal exponent notation is explicitly rejected. This keeps the emitted Pine contract compact and the canonical grammar unambiguous.
- The configured default profile is exact-only: raw formatting is ignored, while a changed numeric value or metric key set is `metric_drift`.
- A project directory was provided empty, so the implementation starts from a fresh Go module rather than modifying an existing upstream checkout.
