# Guidewire ClaimCenter Reference Alignment

This document defines what is now aligned to Guidewire-style claims workflows for reference/demo use, and what remains client-specific for production.

## What Is Aligned Now

1. Workflow vocabulary uses Guidewire claims/payment concepts:
- claim references
- exposure references
- check/payment transaction references
- authority profile references

2. Runtime enforcement reflects authority controls:
- `allow` executes
- `refer` does not execute
- `block` does not execute
- `critical` actions are hard-stopped unless a valid dual-approval override is present
- optional multi-agent lineage controls enforce:
  - root/parent delegation chain
  - spawn depth cap
  - child authority scope cannot exceed parent

3. Board-facing metrics include authority outcomes:
- requested vs executed settlement amount
- out-of-authority attempt amount
- out-of-authority blocked amount
- out-of-authority approved amount (human override)
- unauthorized execution count/amount

4. Scenario pack is Guidewire-labeled and system-of-record traceable:
- `agentic-harness/scenarios_guidewire_claimcenter/`
- per-step metadata includes `system_of_record` and `guidewire_operation`
- multi-agent scenarios include lineage trace fields (`root_agent_id`, `agent_id`, `parent_agent_id`, `delegation_id`, depth)

5. Placement gate reference controls are included:
- delegated authority record checks (`DCOM`/`DDM` style)
- CDR bind payload generation and validation (reference subset)
- bind hard-stop when placement enforcement is enabled and checks fail

## What Is Not Claiming Production Equivalence

1. No direct ClaimCenter tenant/API integration is shipped in this reference harness.
2. No client-specific authority profile sync is implemented.
3. No production IAM/KMS/SOD integration is implemented.
4. No legal claim that this is an official Guidewire product integration.

## How To Run

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 ./scripts/run_guidewire_claimcenter_demo.sh
```

Output:
- `results/controltower/guidewire-demo/<timestamp>/pack_summary.md`
- scenario reports under `results/controltower/guidewire-demo/<timestamp>/<scenario-id>/board_report.md`
- scenario placement artifacts under `results/controltower/guidewire-demo/<timestamp>/<scenario-id>/placement_result.json`

## Assessment Boundary

- Reference-grade alignment is in place for architecture reviews, buyer demonstrations, and control-design discussions.
- Production deployment still requires ClaimCenter API integration, enterprise identity controls, and audit-platform hardening.
