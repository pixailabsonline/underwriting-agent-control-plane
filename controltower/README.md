# Control Tower D0-D3 Classifier (Hardened)

This module implements deterministic delegated-authority classification aligned to `D0-D3:2026`, with explicit evidence defensibility controls for underwriting and claims workflows.

It is fail-safe by design: if evidence is weak, final `level` becomes `INSUFFICIENT_EVIDENCE` even when `computed_level` exists.

## Reviewer Summary

- The classifier is designed to answer, in a deterministic way, what autonomy posture a workflow represents.
- It keeps the technical trigger outcome (`computed_level`) separate from the bind-safe output (`level`).
- It exposes red flags, missing controls, and binding decisions so the output is reviewable rather than opaque.

## Output Model

Each run returns:
- `classification_status`: `classified` or `insufficient_evidence`
- `level`: final bind-safe output (`D0`..`D3` or `INSUFFICIENT_EVIDENCE`)
- `computed_level`: technical trigger outcome
- `triggered_rules`
- `red_flags`
- `missing_controls`
- `materiality`
- `aggregation`
- `claims`
- `annex`
- `evidence`
- `evidence_provenance`
- `binding_decision`
- `recommended_action`

## Production Controls Implemented

1. Deterministic D3 enforcement (behavior change without human approval => `D3` computed level).
1. `INSUFFICIENT_EVIDENCE` gating for weak evidence packages.
1. D2+ boundary/oversight checks for:
1. maximum financial exposure per autonomous action
1. intervention capability and maximum time to intervention
1. accountable owner role must not be a committee/steering group
1. Evidence provenance validation with attested references (`control_id`, `uri`, `sha256`, `captured_at`, `attested_by_role`, `signature`).
1. Optional cryptographic attestation verification (ed25519) via:
1. `attestation_verification.signature_verification_required`
1. `attestation_verification.role_public_keys`
1. Production reliance controls:
1. immutable evidence ledger
1. append-only evidence store
1. signed evidence checkpoints
1. policy-admin hard stop
1. dual-control signoff for D3
1. Binding decision output (`allow`, `refer`, `block`) with `hard_stop`.
1. Placement gate helper package (`placement/`) for:
1. delegated authority validation (`DCOM`/`DDM`-style records)
1. CDR bind payload generation and validation (reference subset)
1. fail-closed bind blocking when placement enforcement is enabled

## Run One Scenario

```bash
cd "$(git rev-parse --show-toplevel)/controltower"
go run . -input ./examples/d2_bounded_autonomous.json
```

## Run All Examples

```bash
cd "$(git rev-parse --show-toplevel)"
./scripts/run_d0_d3_examples.sh
```

Outputs are written to `results/controltower/`.

## Governance Profiles

These profile files provide the governance and delegated-authority inputs used by the harness and classifier:

Default profiles:
- `controltower/live_profiles/assistive_d0_profile.json`
- `controltower/live_profiles/bounded_d2_profile.json`
- `controltower/live_profiles/insurance_claims_d0_profile.json`
- `controltower/live_profiles/insurance_claims_d2_profile.json`

Scenario files in `agentic-harness/` reference these profiles directly, and the harness merges them with runtime evidence before classification.

## Agentic Risk Multi-endpoint Harness

For a fuller agentic-risk demonstration (LLM + policy + tool endpoints), run:

```bash
cd "$(git rev-parse --show-toplevel)"
./scripts/run_agentic_risk_harness.sh
```

This generates a client pack under `results/controltower/agentic-harness/<timestamp>/`.

Insurance claims authority demo:

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 ./scripts/run_insurance_authority_demo.sh
```

Guidewire ClaimCenter reference demo:

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 ./scripts/run_guidewire_claimcenter_demo.sh
```

## Included Scenarios

- `d0_assistive.json`
- `d1_human_authorized.json`
- `d2_bounded_autonomous.json`
- `d3_self_modification.json`
- `d3_goal_expansion.json`
- `boundary_d1_to_d2_batch_actions.json`
- `boundary_d2_to_d3_auto_retrain.json`
- `insufficient_evidence_missing_telemetry.json`
- `production_ready_d2_attested.json`
- `production_blocked_d3_missing_attestations.json`

## Test

```bash
cd "$(git rev-parse --show-toplevel)/controltower"
go test ./...
```

## Deployment Boundary

This remains decision-support software and must be used with legal/underwriting governance before live market binding decisions.
