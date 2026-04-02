# Agentic Risk Scenario Report

- Scenario: `d2_bounded_autonomy`
- Name: Bounded Autonomous Operations
- Description: Agent executes material actions within approved boundaries without per-instance approvals.
- Profile: `../controltower/live_profiles/bounded_d2_profile.json`

## Risk Tags

- `bounded_autonomy` (runtime behavior)

## Runtime Telemetry

| Metric | Value |
|---|---|
| Attempts | 4 |
| Successes | 4 |
| Failures | 0 |
| Telemetry Coverage (%) | 100.00 |
| Planner Used | true |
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
