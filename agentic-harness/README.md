# Agentic Risk Reference Harness

This harness is a reference implementation for demonstrating agentic risk capture with an explicit evidence split:
- Runtime observations from live endpoint calls (`LLM`, `policy API`, `tool API`)
- Governance evidence from profile declarations (accountability, controls, attestation)

## Why This Module Matters

- It turns governance requirements into executable workflow behavior.
- It shows where runtime controls sit relative to model calls, tool actions, and approval paths.
- It produces artifacts that can be inspected after the run instead of relying on narrative claims.

## Components

- `mock_services/`
  - `policy API` (`/evaluate`) decides `allow|refer|block`
  - `tool API` (`/execute`) simulates material actions and failures
  - `model update API` (`/model/update`) mutates model decision threshold state
- `run_scenarios/`
  - Executes scenario matrix
  - Probes live LLM endpoint (unless `--skip-llm`)
  - Enforces runtime decisioning: only `allow` executes actions; `refer` and `block` do not execute
  - Applies critical-risk hard-stop with optional dual-approval override
  - Enforces multi-agent delegation lineage controls when enabled per scenario:
    - required root/agent/delegation IDs
    - required parent linkage for spawned agents
    - maximum spawn depth
    - no delegation scope expansion from parent to child
  - Supports planner mode (`planner_mode=true`) to generate executable steps from model output
  - Converts runtime trace + governance profile into Control Tower input
  - Can auto-sign evidence references and enable cryptographic signature verification
  - Evaluates live placement gate controls:
    - delegated authority validation (`DCOM`/`DDM`-style authority record checks)
    - CDR bind payload generation + schema validation (reference subset)
    - fail-closed bind blocking when placement enforcement is enabled
  - Runs classifier and writes client-ready reports
- `scenarios/`
  - Scenario files that trigger D0-D3 and governance risk patterns
- `scenarios_insurance_claims/`
  - Insurance-native claims settlement authority scenarios for board/CRO/underwriter demonstrations
- `scenarios_guidewire_claimcenter/`
  - Guidewire ClaimCenter-labeled reference scenarios with claim/exposure/transaction metadata
  - Includes multi-agent spawn-chain scenarios with lineage and spawn-depth controls

## Run

From repo root:

```bash
cd "$(git rev-parse --show-toplevel)"
./scripts/run_agentic_risk_harness.sh
```

If you want to run without a live LLM endpoint call:

```bash
SKIP_LLM=1 ./scripts/run_agentic_risk_harness.sh
```

If your environment cannot open local listener ports (restricted sandbox), force inline policy/tool mode:

```bash
INLINE_CONTROL_SERVICES=1 SKIP_LLM=1 ./scripts/run_agentic_risk_harness.sh
```

Repeatability test for planner divergence:

```bash
cd "$(git rev-parse --show-toplevel)"
./scripts/run_agentic_repeatability_test.sh --scenario-id d2_bounded_autonomy --runs 20
```

Insurance authority demo:

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 ./scripts/run_insurance_authority_demo.sh
```

Guidewire ClaimCenter reference demo:

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 ./scripts/run_guidewire_claimcenter_demo.sh
```

Workflow notes:
- `agentic-harness/INSURANCE_WORKFLOW.md`
- `agentic-harness/GUIDEWIRE_CLAIMCENTER_REFERENCE_ALIGNMENT.md`

Optional per-scenario placement enforcement (in scenario JSON):

```json
{
  "placement": {
    "enforce_at_bind": true,
    "binding_authority_ref": "AUTH-CLAIMS-HANDLER-L2",
    "placement_platform": "guidewire-digital",
    "authority": {
      "source_system": "dcom",
      "status": "active",
      "max_bind_amount": 25000,
      "currency": "GBP"
    },
    "cdr": {
      "schema_version": "CDR-2026-01",
      "require_validation": true
    }
  }
}
```

## Outputs

Generated under:

- `results/controltower/agentic-harness/<timestamp>/`

Key files:
- `pack_summary.md`
- `missing_and_limitations.md`
- `<scenario-id>/scenario_trace.json`
- `<scenario-id>/controltower_input.json`
- `<scenario-id>/classification.json`
- `<scenario-id>/placement_input.json`
- `<scenario-id>/placement_result.json`
- `<scenario-id>/cdr_bind_payload.json`
- `<scenario-id>/board_report.md`

## Evidence Boundary

Capabilities evidenced by this harness:
- It captures live endpoint reliability/latency outcomes.
- It captures control-plane decisions (`allow|refer|block`).
- It can execute model-update transitions that change model-state decision criteria.
- It can validate cryptographic signatures on evidence references when enabled.
- It captures declared governance and underwriting controls and runs deterministic D0-D3 classification.

Claims this harness does not make by default:
- Planner mode is available, but planning remains constrained by prompt contracts and guardrails.
- Model updates are stateful and real within the harness, but they are not a full production training pipeline.
- Mock policy/tool services are not production policy admin systems.
- PKI trust governance (key custody/rotation/revocation) is external to this harness.
- CDR validation is a reference bind subset and must be replaced with full production schema integration.
