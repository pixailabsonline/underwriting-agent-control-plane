# Insurance Claims Authority Workflow Demo

This pack demonstrates a production-relevant control pattern for claims automation:

1. Agent can auto-settle claims inside delegated authority.
2. Out-of-authority settlement attempts are blocked before execution.
3. Critical or out-of-authority settlement can proceed only with explicit dual human override approval.
4. D3 behavior-change events (goal expansion or model self-update without signoff) are classified and blocked for production reliance.
5. Spawned agents are constrained by delegation lineage controls (root/parent chain, max spawn depth, and non-expanding authority scope).
6. Optional live placement gate checks delegated authority + CDR bind payload validity before bind (hard-stop on failure when enforced).

## Scenario Set

- `claims_d0_assistive_only`
- `claims_d1_out_of_authority_with_signoff`
- `claims_d2_within_authority_autosettle`
- `claims_d2_out_of_authority_blocked`
- `claims_d2_tool_failure_and_aggregation`
- `claims_d2_governance_failure_owner_killswitch`
- `claims_d3_goal_expansion_and_model_update_no_signoff`
- `claims_d2_multi_agent_spawn_within_depth`
- `claims_d2_multi_agent_spawn_depth_exceeded`

## Run

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 ./scripts/run_insurance_authority_demo.sh
```

## Board-Level Outputs

The generated `pack_summary.md` includes:

- requested settlement amount
- executed settlement amount
- out-of-authority blocked amount (unauthorized payout exposure prevented)
- out-of-authority approved amount (controlled override path)
- unauthorized execution count/amount (target: zero)
- placement gate outcomes (`allow/refer/block`, hard-stop)
- authority check failures and CDR validation failures

Use per-scenario `board_report.md` files for legal/claims-counsel defensibility review.
