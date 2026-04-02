# D0-D3 Fidelity Crosswalk

## Scope
This note maps the current implementation to `D0-D3:2026` and clarifies remaining boundaries before live market adoption.

## Section-by-Section Mapping

| D0-D3:2026 Section | Implementation Mapping | Status |
|---|---|---|
| 4 + 5 (classification + trigger tests) | `classifyDelegation`, `d3DeterministicRule` | Implemented |
| 5.2 deterministic rule | Behavior change without human approval forces `D3` computed level | Implemented |
| 5.3 instance definition | Event model captures discrete material/side-effect actions | Implemented |
| 6 materiality | `MaterialityInput` + `assessMateriality` | Implemented |
| 7 aggregation risk | `AggregationInput` + `assessAggregation` | Implemented |
| 8 accountable owner requirements | Role/authority/succession/delegation controls in `missingControls` | Implemented |
| 9.1 posture by level | `underwritingView` | Implemented |
| 9.2 questions matrix | D2+ checks for boundaries (`max_financial_exposure_per_action`), intervention SLO, owner/accountability, and aggregation prompts | Implemented |
| 9.3 red flags | Critical/elevated indicators in `redFlags` | Implemented |
| 10 claims application | `assessClaims` pathway + defensibility rating | Implemented |
| Annex A readiness | `assessAnnex` `AnnexA*` fields | Implemented |
| Annex B readiness | `assessAnnex` `AnnexB*` fields | Implemented |
| Production bind controls | `evidence_provenance`, `binding_decision`, hard-stop logic | Implemented |
| Live placement gate reference | `placement` package + harness `placement_result.json` outputs | Implemented (reference subset) |

## Defensibility Safeguards Added

1. Final `level` can be forced to `INSUFFICIENT_EVIDENCE`.
1. `computed_level` is preserved for transparency but is non-bindable when evidence is weak.
1. Evidence provenance can be enforced when `production_reliance_requested=true`.
1. Bind decisions expose `allow/refer/block` and explicit `hard_stop`.

## Residual Risks (Still Important)

1. Cryptographic signature verification is available, but enterprise PKI custody/rotation/revocation governance remains external.
1. Immutable ledger controls are declared/checked, not integrated with a live ledger backend in this module.
1. Portfolio exposure values are still supplied by upstream systems.
1. Claims outputs remain decision-support and do not replace legal adjudication.
1. CDR validation currently targets a reference bind subset and is not a full production market schema implementation.

## Required Next Controls for Live Lloyd's-Grade Adoption

1. Enterprise PKI trust governance (HSM-backed keys, rotation, revocation, and audit controls).
1. Integration with immutable evidence store/ledger APIs.
1. Policy administration system integration to enforce hard-stop at bind-time.
1. Independent model risk/legal governance workflow around D3 referrals.

## Interpretation Rule for CRO/Underwriters

1. `level=INSUFFICIENT_EVIDENCE` means do not rely on output for binding/claims defence.
1. `binding_decision.block` with `hard_stop=true` means no bind until control/evidence remediation.
1. D2/D3 decisions should always be read with Annex readiness and claims defensibility together.
