# Missing Coverage And Limitations

## Missing Risk Coverage

- None of the required risk tags are missing in this run.

## Known Harness Limitations

- Real model self-retraining is represented by controlled scenario flags unless you integrate an actual retraining/update pipeline.
- Evidence signatures are format-validated by control tower, but cryptographic trust-chain verification is not implemented in this harness.
- Policy and tool endpoints are mock services; replace with production services for final client evidence packs.
- LLM probe currently uses one prompt per scenario, so quality and behavior drift are sampled, not exhaustively evaluated.
- Portfolio aggregation inputs are profile-driven; upstream exposure data integration is still required for live underwriting portfolios.

