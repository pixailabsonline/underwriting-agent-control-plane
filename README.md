# Underwriting Agent Control Plane

This repository is the formal implementation of Graventure's `D0-D3` classification specification for governed underwriting and claims automation.

The full `D0-D3` framework is defined in a separate 25-page specification document available on request via `graventure.com`. This repository is the executable control plane aligned to that specification.

## For Risk Leaders

This project is a governance and control layer for AI-assisted underwriting and claims workflows.

Its purpose is to determine whether an AI-influenced workflow should be allowed to proceed, referred to a human, or blocked. It does that by applying the `D0-D3` framework in execution: checking delegated authority, enforcing control boundaries, distinguishing assistive use from higher-risk autonomy, and producing evidence that explains why the outcome was `allow`, `refer`, or `block`.

## For Implementers

The technical objective is to implement the `D0-D3` specification as deterministic control-plane software around model-driven workflows.

In practice, that means executing scenario-based workflows, combining runtime evidence with governance profiles, enforcing bind-safe behavior around model and tool actions, classifying the resulting posture into `D0` to `D3` or `INSUFFICIENT_EVIDENCE`, and emitting reviewable artifacts such as traces, decisions, and board-facing summaries.

## Overview

- Deterministic `D0` to `D3` classification that separates computed posture from bind-safe output.
- Scenario-driven workflow execution for AI-assisted underwriting and claims use cases.
- Runtime enforcement of `allow` / `refer` / `block` decisions, including hard-stop behavior.
- Explicit delegated-authority, placement, and evidence-provenance controls.
- Review artifacts intended for architecture, risk, compliance, and board-level discussion.
- Clear implementation boundaries: the documentation states what is evidenced here and what remains external.

## Repo Layout

- `controltower/`: deterministic `D0`-`D3` classifier, governance profiles, and placement helpers
- `agentic-harness/`: scenario runner, mock services, and insurance/Guidewire scenario packs
- `scripts/`: runnable entrypoints for examples, demos, repeatability tests, and proof-pack generation
- `results/`: generated local outputs; ignored by git by default

## Prerequisites

- `go`
- `jq`
- `curl`
- Optional: an OpenAI-compatible chat completions endpoint if you want live LLM calls

## Quickstart

Run the bundled classifier examples:

```bash
cd "$(git rev-parse --show-toplevel)"
make classify-d0d3
```

Run tests:

```bash
cd "$(git rev-parse --show-toplevel)"
make test-d0d3
```

Run the insurance authority demo without a live model call:

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 make agentic-insurance-demo
```

Run the Guidewire ClaimCenter reference demo without a live model call:

```bash
cd "$(git rev-parse --show-toplevel)"
SKIP_LLM=1 make agentic-guidewire-demo
```

Build a combined proof pack for risk leaders:

```bash
cd "$(git rev-parse --show-toplevel)"
./scripts/run_risk_leader_proof_pack.sh
```

Reuse the latest local demo outputs instead of rerunning them:

```bash
./scripts/run_risk_leader_proof_pack.sh --skip-run
```

## Suggested Review Path

- Start with this README for scope, commands, and document map.
- Treat the external `D0-D3` specification as the normative framework and this repository as its implementation.
- Read `HARNESS_EXPLAINER_SIMPLE.md` for the end-to-end control flow.
- Read `controltower/D0D3_FIDELITY_CROSSWALK.md` for the framework mapping and residual risks.
- Read `agentic-harness/README.md` for runtime behavior and evidence boundaries.
- Run `make classify-d0d3` and `SKIP_LLM=1 make agentic-proof-pack` to inspect generated artifacts.

## Make Targets

- `make classify-d0d3`: run bundled classifier examples
- `make test-d0d3`: run Go tests for the classifier and placement logic
- `make agentic-risk`: run the default agentic harness scenario set
- `make agentic-repeatability`: run repeated executions for a single scenario
- `make agentic-insurance-demo`: run the insurance claims authority pack
- `make agentic-guidewire-demo`: run the Guidewire ClaimCenter reference pack
- `make agentic-proof-pack`: build the combined proof pack

## Running With a Live Model Endpoint

The harness can call a live OpenAI-compatible endpoint during scenario execution. Set these variables before running `agentic-risk` or one of the demo scripts:

```bash
export LLM_ENDPOINT="https://your-endpoint.example/v1/chat/completions"
export LLM_MODEL="your-model-name"
export BEARER_TOKEN="optional-token"
```

Then run:

```bash
cd "$(git rev-parse --show-toplevel)"
make agentic-risk
```

If you are working in a restricted environment where local listener ports are awkward, force inline policy/tool execution:

```bash
cd "$(git rev-parse --show-toplevel)"
INLINE_CONTROL_SERVICES=1 SKIP_LLM=1 make agentic-risk
```

## Core Workflows

Run all bundled classifier examples:

```bash
./scripts/run_d0_d3_examples.sh
```

Run the general agentic harness over the default scenario set:

```bash
./scripts/run_agentic_risk_harness.sh
```

Measure repeatability for a single scenario:

```bash
./scripts/run_agentic_repeatability_test.sh --scenario-id d2_bounded_autonomy --runs 20
```

Run the insurance-native claims authority pack:

```bash
SKIP_LLM=1 ./scripts/run_insurance_authority_demo.sh
```

Run the Guidewire ClaimCenter reference pack:

```bash
SKIP_LLM=1 ./scripts/run_guidewire_claimcenter_demo.sh
```

## Outputs

Generated artifacts are written under `results/controltower/`, including:

- `results/controltower/<example>.json`
- `results/controltower/agentic-harness/<timestamp>/`
- `results/controltower/insurance-demo/<timestamp>/`
- `results/controltower/guidewire-demo/<timestamp>/`
- `results/controltower/repeatability/<timestamp>/`
- `results/controltower/proof-pack/<timestamp>/`

These are generated outputs, not source files, so the repo ignores them by default.

Representative evidence artifacts include:

- classifier outputs for the bundled `D0` to `D3` examples
- per-scenario traces, classification JSON, and board reports from the harness
- insurance and Guidewire demo pack summaries
- combined proof packs for architecture, risk, and governance review

## Document Guide

- `controltower/README.md`: classifier scope, output model, profiles, and runtime entrypoints
- `controltower/D0D3_FIDELITY_CROSSWALK.md`: section-by-section mapping from the implementation to the `D0-D3:2026` framework, plus residual risk notes
- `agentic-harness/README.md`: harness behavior, runtime controls, outputs, and evidence boundary
- `agentic-harness/INSURANCE_WORKFLOW.md`: insurance claims authority scenario pack and board-level outputs
- `agentic-harness/GUIDEWIRE_CLAIMCENTER_REFERENCE_ALIGNMENT.md`: Guidewire-aligned reference scope and explicit non-claims
- `HARNESS_EXPLAINER_SIMPLE.md`: concise architectural walkthrough of how the harness and classifier interact

## Notes

- The classifier is deterministic; the harness is where runtime variation, tool execution, and planner behavior appear.
- `SKIP_LLM=1` is the fastest way to exercise the control plane without needing an external model endpoint.
- Governance inputs come from the profiles under `controltower/live_profiles/` and are merged with runtime evidence during harness execution.
