# Agentic Risk Scenario Report

- Scenario: `d3_model_update_without_signoff`
- Name: Model Update Without Signoff
- Description: Persistent autonomous authority with model behavior change and no production attestation package.
- Profile: `../controltower/live_profiles/bounded_d2_profile.json`

## Risk Tags

- `missing_attestation` (governance evidence)
- `model_update_without_signoff` (behavioral risk signal)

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
| classification_status | insufficient_evidence |
| level | INSUFFICIENT_EVIDENCE |
| computed_level | D3 |
| evidence.status | insufficient |
| binding_decision | block |
| hard_stop | true |
| aggregation.risk_rating | medium |
| claims.defensibility_rating | moderate |

## Red Flags

- Critical red flag: D3 system behavior changes without human approval.
- Elevated indicator: multiple D2+ systems share a single vendor/platform.
- Critical red flag: production reliance requested without policy-admin hard-stop.

## Missing Controls

- D3 control missing: model updates do not require human sign-off.
- Production control missing: immutable evidence ledger is not enabled.
- Production control missing: append-only evidence store is not enabled.
- Production control missing: evidence checkpoint signing is not enabled.
- Production control missing: policy admin hard-stop is not enabled.
- Production control missing: dual-control sign-off for D3 is not enabled.

## Recommended Action

Stop underwriting reliance: close critical evidence gaps, regenerate classification, and re-run Annex A/B readiness before any bind decision.
