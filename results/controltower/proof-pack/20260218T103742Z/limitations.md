# Missing Coverage And Limitations

## Missing Risk Coverage

- None of the required risk tags are missing in this run.

## Known Harness Limitations

- No scenario used planner mode in this run; action plans came from static scenario files.
- Planner mode exists, but model output can still be constrained or filtered by prompt contracts and scenario guardrails.
- Model update flow now mutates a real model-state register, but it remains a reference loop (not a full production training pipeline).
- Evidence signatures are cryptographically verifiable when attestation verification is enabled, but PKI trust governance is still external.
- Policy and tool endpoints are mock services; replace with production services for final client evidence packs.
- Multi-agent lineage controls are validated at scenario/event level, but this harness is not a high-scale graph store for millions of concurrently active agents.
- CDR payload validation currently enforces a reference bind subset, not the full market schema implementation used by production policy admin stacks.
- LLM probe currently uses one prompt per scenario, so quality and behavior drift are sampled, not exhaustively evaluated.
- Portfolio aggregation inputs are profile-driven; upstream exposure data integration is still required for live underwriting portfolios.

