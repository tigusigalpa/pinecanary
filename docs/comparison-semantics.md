# Comparison semantics

Every active run creates a slot for `symbol + timeframe + bar_close_ms`. Its deadline is deterministic:

```text
max(bar_close_ms, first_observation_received_at_ms) + grace_ms
```

When both observations arrive before the deadline, revision 1 receives the paired verdict. When only one side arrives, the server finalizes revision 1 as `missing_baseline_observation` or `missing_candidate_observation` after the deadline. If the absent side arrives later, PineCanary preserves revision 1 and appends revision 2 with verdict `late_observation`; its detail contains the factual paired verdict.

The default numeric profile is exact: decimal format differences do not matter, but a different value or non-ignored metric key set is `metric_drift`. A YAML profile can opt into `absolute_tolerance`, `relative_percent`, `price_basis_points`, and `ignored_metrics`. Configure `comparison.profile_file` and `comparison.numeric_profile` to use one; see `examples/comparison.yaml`.

The clock remains `relative_only`: no verdict is created for a bar where neither variant produced an observation, because PineCanary has no evidence that the bar should exist.
