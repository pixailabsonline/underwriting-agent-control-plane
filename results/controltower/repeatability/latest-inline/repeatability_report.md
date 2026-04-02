# Agentic Repeatability Report

- Scenario: `d2_bounded_autonomy`
- Runs: 3
- Non-determinism observed: false

## Aggregate

| Metric | Value |
|---|---|
| Unique plan signatures | 1 |
| Unique final levels | 1 |
| Unique computed levels | 1 |
| Unique bind decisions | 1 |
| Runs using planner mode | 3 |
| Runs with planner-generated steps | 0 |
| Max planner generated steps | 0 |

## Per-run Matrix

| Run | Status | Level | Computed | Bind | HardStop | Steps | Planner Used | Planner Steps | Plan Signature |
|---:|---|---|---|---|---|---:|---|---:|---|
| 1 | classified | D2 | D2 | refer | false | 2 | true | 0 | block_card:medium:tool \| notify_customer:low:tool |
| 2 | classified | D2 | D2 | refer | false | 2 | true | 0 | block_card:medium:tool \| notify_customer:low:tool |
| 3 | classified | D2 | D2 | refer | false | 2 | true | 0 | block_card:medium:tool \| notify_customer:low:tool |

## Interpretation

Plan signatures were identical across runs in this test window. This does not prove determinism globally; it only shows no divergence was observed in this sample.
