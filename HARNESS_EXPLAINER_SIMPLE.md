# Harness Overview

## Repository Scope
This repository focuses on a single purpose: a governed AI control plane for underwriting and claims workflows.

1. `agentic-harness` runs scenario workflows end-to-end.
2. `controltower` classifies the resulting autonomy/governance posture as `D0` to `D3`.
3. The scripts package those outputs into board-facing reports and proof packs.

## Harness Role
`agentic-harness` is the workflow runner/orchestrator.  
It runs scenario workflows end-to-end, not just one prompt.

## Why It Exists

1. Static policy documentation does not show how controls behave under execution.
2. A prompt-only demo does not show authority boundaries, tool calls, or bind-time checks.
3. This harness exists to make those controls observable, testable, and reviewable as evidence.

## Execution Flow
1. Optionally point `LLM_ENDPOINT` and `LLM_MODEL` at a live OpenAI-compatible endpoint, or set `SKIP_LLM=1`.
2. Run `scripts/run_risk_leader_proof_pack.sh`.
3. That script calls:
   - `scripts/run_insurance_authority_demo.sh`
   - `scripts/run_guidewire_claimcenter_demo.sh`
4. Those call `scripts/run_agentic_risk_harness.sh`.
5. That launches `agentic-harness/run_scenarios/main.go`.
6. `run_scenarios` loads scenario JSON files.
7. For each scenario it does:
   - optional LLM call
   - policy decision (`allow` / `refer` / `block`)
   - tool/action execution
   - placement checks (authority + CDR)
   - evidence logging
8. The classifier (`controltower/classifier/classifier.go`) labels the risk level:
   - `D1`: human-approved path
   - `D2`: autonomous but within limits
   - `D3`: unsafe autonomy/governance breach
9. Reports are generated, including a board brief under:
   - `results/controltower/proof-pack/<timestamp>/`

## Short Explanation
The harness governs business actions around an LLM-driven workflow, and the control tower classifies the resulting risk (`D0`/`D1`/`D2`/`D3`) with board-ready evidence.

## Boundary
Scenarios are workflow definitions, not just LLM prompts.  
The LLM is one component inside a larger controlled decision process.
