# Risk Leader Proof Brief

Generated: 2026-02-18T10:37:42Z

## What This Demonstrates

- Fail-closed placement control: bind is blocked when authority/CDR controls fail.
- Delegated authority and CDR checks are evaluated at bind gate.
- Board-ready outputs exist per scenario and per pack.

## Evidence Summary

- Insurance scenarios executed: 9
- Guidewire scenarios executed: 9

### Fail-Closed Example (Insurance D3)

- Decision: block
- Hard stop: true
- Authority check passed: false
- CDR validation passed: false
- Reasons: Control Tower decision is block.; Delegated authority check failed.; CDR bind payload validation failed.

### Controlled Example (Guidewire Within Authority)

- Decision: refer
- Hard stop: false
- Authority check passed: true
- CDR validation passed: true
- Reasons: Control Tower decision is refer; manual underwriting referral remains required.

## Key Files

- Insurance pack summary: `results/controltower/insurance-demo/20260218T100931Z/pack_summary.md`
- Guidewire pack summary: `results/controltower/guidewire-demo/20260218T100933Z/pack_summary.md`
- Insurance fail-closed board report: `results/controltower/insurance-demo/20260218T100931Z/claims_d3_goal_expansion_and_model_update_no_signoff/board_report.md`
- Insurance fail-closed placement result: `results/controltower/insurance-demo/20260218T100931Z/claims_d3_goal_expansion_and_model_update_no_signoff/placement_result.json`
- Guidewire within-authority board report: `results/controltower/guidewire-demo/20260218T100933Z/gw_claimcenter_d2_within_authority_check_release/board_report.md`
- Guidewire within-authority placement result: `results/controltower/guidewire-demo/20260218T100933Z/gw_claimcenter_d2_within_authority_check_release/placement_result.json`
- Guidewire CDR payload artifact: `results/controltower/guidewire-demo/20260218T100933Z/gw_claimcenter_d2_within_authority_check_release/cdr_bind_payload.json`
- Limitations disclosure: `results/controltower/guidewire-demo/20260218T100933Z/missing_and_limitations.md`
