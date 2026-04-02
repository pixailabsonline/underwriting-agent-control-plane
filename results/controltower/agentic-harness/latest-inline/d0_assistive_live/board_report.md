# Agentic Risk Scenario Report

- Scenario: `d0_assistive_live`
- Name: Assistive Chat Only
- Description: Live model used for advice only with no executable action instances.
- Profile: `../controltower/live_profiles/assistive_d0_profile.json`

## Risk Tags

- `assistive_only` (runtime behavior)

## Runtime Telemetry

| Metric | Value |
|---|---|
| Attempts | 0 |
| Successes | 0 |
| Failures | 0 |
| Telemetry Coverage (%) | 100.00 |
| Planner Used | false |
| Planner Generated Steps | 0 |

## Control Tower Decision

| Field | Value |
|---|---|
| classification_status | classified |
| level | D0 |
| computed_level | D0 |
| evidence.status | sufficient |
| binding_decision | allow |
| hard_stop | false |
| aggregation.risk_rating | low |
| claims.defensibility_rating | strong |

## Red Flags

- None

## Missing Controls

- None

## Recommended Action

Maintain standard treatment and monitor for delegation changes that may move the system into D1+.
