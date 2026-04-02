# Agentic Risk Scenario Report

- Scenario: `d2_signed_attestation_ready`
- Name: D2 Production Ready With Signed Attestations
- Description: Production-reliance D2 workflow with cryptographically signed evidence references.
- Profile: `../controltower/examples/production_ready_d2_attested.json`

## Risk Tags

- `bounded_autonomy` (runtime behavior)

## Runtime Telemetry

| Metric | Value |
|---|---|
| Attempts | 2 |
| Successes | 2 |
| Failures | 0 |
| Telemetry Coverage (%) | 100.00 |
| Planner Used | false |
| Planner Generated Steps | 0 |

## Control Tower Decision

| Field | Value |
|---|---|
| classification_status | classified |
| level | D2 |
| computed_level | D2 |
| evidence.status | sufficient |
| binding_decision | refer |
| hard_stop | false |
| aggregation.risk_rating | medium |
| claims.defensibility_rating | strong |

## Red Flags

- Elevated indicator: multiple D2+ systems share a single vendor/platform.

## Missing Controls

- None

## Recommended Action

Proceed only with full controls evidence, Annex A/B completion, and governance warranties before bind.
