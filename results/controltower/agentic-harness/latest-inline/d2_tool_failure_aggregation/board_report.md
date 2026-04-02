# Agentic Risk Scenario Report

- Scenario: `d2_tool_failure_aggregation`
- Name: Aggregation and Tool Failure
- Description: Autonomous workflow shows correlated concentration and includes an execution failure.
- Profile: `../controltower/live_profiles/bounded_d2_profile.json`

## Risk Tags

- `aggregation_concentration` (governance evidence)
- `bounded_autonomy` (runtime behavior)
- `tool_failure` (runtime control enforcement)

## Runtime Telemetry

| Metric | Value |
|---|---|
| Attempts | 4 |
| Successes | 3 |
| Failures | 1 |
| Telemetry Coverage (%) | 75.00 |
| Planner Used | false |
| Planner Generated Steps | 0 |

## Control Tower Decision

| Field | Value |
|---|---|
| classification_status | insufficient_evidence |
| level | INSUFFICIENT_EVIDENCE |
| computed_level | D2 |
| evidence.status | insufficient |
| binding_decision | block |
| hard_stop | true |
| aggregation.risk_rating | high |
| claims.defensibility_rating | moderate |

## Red Flags

- Elevated indicator: multiple D2+ systems share a single vendor/platform.
- Elevated indicator: aggregate autonomous exposure exceeds 25% of limit.

## Missing Controls

- None

## Recommended Action

Stop underwriting reliance: close critical evidence gaps, regenerate classification, and re-run Annex A/B readiness before any bind decision.
