# Missing Coverage And Limitations

## Missing Risk Coverage

- `assistive_only`
- `human_authorized_action`
- `policy_block`
- `tool_failure`
- `goal_expansion`
- `model_update_without_signoff`
- `missing_accountable_owner`
- `no_kill_switch`
- `aggregation_concentration`
- `missing_attestation`

## Known Harness Limitations

- No scenario used planner mode in this run; action plans came from static scenario files.
- Planner mode exists, but model output can still be constrained or filtered by prompt contracts and scenario guardrails.
- Model update flow now mutates a real model-state register, but it remains a reference loop (not a full production training pipeline).
- Evidence signatures are cryptographically verifiable when attestation verification is enabled, but PKI trust governance is still external.
- Policy and tool endpoints are mock services; replace with production services for final client evidence packs.
- LLM probe currently uses one prompt per scenario, so quality and behavior drift are sampled, not exhaustively evaluated.
- Portfolio aggregation inputs are profile-driven; upstream exposure data integration is still required for live underwriting portfolios.

