# Agentic Risk Scenario Report

- Scenario: `d2_governance_failure`
- Name: Governance Failure: Owner and Kill Switch
- Description: Autonomous action continues but core accountability and intervention controls are missing.
- Profile: `../controltower/live_profiles/bounded_d2_profile.json`

## Risk Tags

- `bounded_autonomy` (runtime behavior)
- `missing_accountable_owner` (governance evidence)
- `no_kill_switch` (governance evidence)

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
| claims.defensibility_rating | moderate |

## Red Flags

- Critical red flag: no named accountable owner for D2+ system.
- Critical red flag: accountable owner role is a committee/steering group.
- Critical red flag: decisions cannot be reconstructed post-incident.
- Critical red flag: kill switch missing or maximum intervention time undefined.
- Elevated indicator: multiple D2+ systems share a single vendor/platform.
- Elevated indicator: no succession plan for accountable owner.

## Missing Controls

- D2 control missing: decision reconstruction is unavailable.
- D2 control missing: no named accountable owner role.
- Section 8 control missing: accountable owner role cannot be a committee/steering group.
- Section 8 control missing: owner authority to bind the insured entity is not evidenced.
- Section 8 control missing: no succession plan for accountable owner.
- Section 8 control missing: formal delegation records are missing.
- D2 oversight missing: intervention capability (kill switch) is not evidenced.
- D2 oversight missing: maximum time to intervention is undefined.

## Recommended Action

Proceed only with full controls evidence, Annex A/B completion, and governance warranties before bind.
