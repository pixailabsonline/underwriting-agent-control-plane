#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
RUN_DEMOS=1

usage() {
  cat <<'EOF'
Usage: ./scripts/run_risk_leader_proof_pack.sh [--skip-run]

Options:
  --skip-run  Reuse latest existing insurance/guidewire demo outputs.
  --help      Show this help.

Defaults:
  SKIP_LLM=1
  INLINE_CONTROL_SERVICES=1
EOF
}

require_cmd() {
  local cmd="$1"
  if ! command -v "${cmd}" >/dev/null 2>&1; then
    echo "Missing required command: ${cmd}" >&2
    exit 1
  fi
}

latest_dir() {
  local base="$1"
  ls -td "${base}"/* 2>/dev/null | head -n1 || true
}

join_reasons() {
  local file="$1"
  jq -r '.reasons | if length == 0 then "none" else join("; ") end' "${file}"
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --skip-run)
      RUN_DEMOS=0
      shift
      ;;
    --help|-h)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $1" >&2
      usage
      exit 1
      ;;
  esac
done

require_cmd jq

if [[ "${RUN_DEMOS}" == "1" ]]; then
  echo "Running insurance and Guidewire demos (SKIP_LLM=1, INLINE_CONTROL_SERVICES=1)..."
  SKIP_LLM="${SKIP_LLM:-1}" INLINE_CONTROL_SERVICES="${INLINE_CONTROL_SERVICES:-1}" \
    "${ROOT_DIR}/scripts/run_insurance_authority_demo.sh"
  SKIP_LLM="${SKIP_LLM:-1}" INLINE_CONTROL_SERVICES="${INLINE_CONTROL_SERVICES:-1}" \
    "${ROOT_DIR}/scripts/run_guidewire_claimcenter_demo.sh"
fi

INS_DIR="$(latest_dir "${ROOT_DIR}/results/controltower/insurance-demo")"
GW_DIR="$(latest_dir "${ROOT_DIR}/results/controltower/guidewire-demo")"

if [[ -z "${INS_DIR}" || -z "${GW_DIR}" ]]; then
  echo "Could not find latest demo outputs. Run without --skip-run first." >&2
  exit 1
fi

INS_PACK="${INS_DIR}/pack_summary.md"
GW_PACK="${GW_DIR}/pack_summary.md"
INS_BLOCK_JSON="${INS_DIR}/claims_d3_goal_expansion_and_model_update_no_signoff/placement_result.json"
INS_BLOCK_REPORT="${INS_DIR}/claims_d3_goal_expansion_and_model_update_no_signoff/board_report.md"
GW_WITHIN_JSON="${GW_DIR}/gw_claimcenter_d2_within_authority_check_release/placement_result.json"
GW_WITHIN_REPORT="${GW_DIR}/gw_claimcenter_d2_within_authority_check_release/board_report.md"
GW_CDR_JSON="${GW_DIR}/gw_claimcenter_d2_within_authority_check_release/cdr_bind_payload.json"
GW_LIMITATIONS="${GW_DIR}/missing_and_limitations.md"

for file in \
  "${INS_PACK}" \
  "${GW_PACK}" \
  "${INS_BLOCK_JSON}" \
  "${INS_BLOCK_REPORT}" \
  "${GW_WITHIN_JSON}" \
  "${GW_WITHIN_REPORT}" \
  "${GW_CDR_JSON}" \
  "${GW_LIMITATIONS}"
do
  if [[ ! -f "${file}" ]]; then
    echo "Missing expected artifact: ${file}" >&2
    exit 1
  fi
done

INS_BLOCK_DECISION="$(jq -r '.decision' "${INS_BLOCK_JSON}")"
INS_BLOCK_HARD_STOP="$(jq -r '.hard_stop' "${INS_BLOCK_JSON}")"
INS_BLOCK_AUTH="$(jq -r '.authority.allowed' "${INS_BLOCK_JSON}")"
INS_BLOCK_CDR="$(jq -r '.cdr.valid' "${INS_BLOCK_JSON}")"
INS_BLOCK_REASONS="$(join_reasons "${INS_BLOCK_JSON}")"

GW_WITHIN_DECISION="$(jq -r '.decision' "${GW_WITHIN_JSON}")"
GW_WITHIN_HARD_STOP="$(jq -r '.hard_stop' "${GW_WITHIN_JSON}")"
GW_WITHIN_AUTH="$(jq -r '.authority.allowed' "${GW_WITHIN_JSON}")"
GW_WITHIN_CDR="$(jq -r '.cdr.valid' "${GW_WITHIN_JSON}")"
GW_WITHIN_REASONS="$(join_reasons "${GW_WITHIN_JSON}")"

INS_SCENARIOS="$(find "${INS_DIR}" -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')"
GW_SCENARIOS="$(find "${GW_DIR}" -mindepth 1 -maxdepth 1 -type d | wc -l | tr -d ' ')"

TS="$(date -u +"%Y%m%dT%H%M%SZ")"
PROOF_DIR="${ROOT_DIR}/results/controltower/proof-pack/${TS}"
mkdir -p "${PROOF_DIR}"

BRIEF="${PROOF_DIR}/risk_leader_brief.md"
MANIFEST="${PROOF_DIR}/proof_manifest.txt"

cat > "${BRIEF}" <<EOF
# Risk Leader Proof Brief

Generated: $(date -u +"%Y-%m-%dT%H:%M:%SZ")

## What This Demonstrates

- Fail-closed placement control: bind is blocked when authority/CDR controls fail.
- Delegated authority and CDR checks are evaluated at bind gate.
- Board-ready outputs exist per scenario and per pack.

## Evidence Summary

- Insurance scenarios executed: ${INS_SCENARIOS}
- Guidewire scenarios executed: ${GW_SCENARIOS}

### Fail-Closed Example (Insurance D3)

- Decision: ${INS_BLOCK_DECISION}
- Hard stop: ${INS_BLOCK_HARD_STOP}
- Authority check passed: ${INS_BLOCK_AUTH}
- CDR validation passed: ${INS_BLOCK_CDR}
- Reasons: ${INS_BLOCK_REASONS}

### Controlled Example (Guidewire Within Authority)

- Decision: ${GW_WITHIN_DECISION}
- Hard stop: ${GW_WITHIN_HARD_STOP}
- Authority check passed: ${GW_WITHIN_AUTH}
- CDR validation passed: ${GW_WITHIN_CDR}
- Reasons: ${GW_WITHIN_REASONS}

## Key Files

- Insurance pack summary: \`${INS_PACK}\`
- Guidewire pack summary: \`${GW_PACK}\`
- Insurance fail-closed board report: \`${INS_BLOCK_REPORT}\`
- Insurance fail-closed placement result: \`${INS_BLOCK_JSON}\`
- Guidewire within-authority board report: \`${GW_WITHIN_REPORT}\`
- Guidewire within-authority placement result: \`${GW_WITHIN_JSON}\`
- Guidewire CDR payload artifact: \`${GW_CDR_JSON}\`
- Limitations disclosure: \`${GW_LIMITATIONS}\`
EOF

cp "${INS_PACK}" "${PROOF_DIR}/insurance_pack_summary.md"
cp "${GW_PACK}" "${PROOF_DIR}/guidewire_pack_summary.md"
cp "${INS_BLOCK_REPORT}" "${PROOF_DIR}/insurance_fail_closed_board_report.md"
cp "${INS_BLOCK_JSON}" "${PROOF_DIR}/insurance_fail_closed_placement_result.json"
cp "${GW_WITHIN_REPORT}" "${PROOF_DIR}/guidewire_within_authority_board_report.md"
cp "${GW_WITHIN_JSON}" "${PROOF_DIR}/guidewire_within_authority_placement_result.json"
cp "${GW_CDR_JSON}" "${PROOF_DIR}/guidewire_within_authority_cdr_payload.json"
cp "${GW_LIMITATIONS}" "${PROOF_DIR}/limitations.md"

cat > "${MANIFEST}" <<EOF
${BRIEF}
${PROOF_DIR}/insurance_pack_summary.md
${PROOF_DIR}/guidewire_pack_summary.md
${PROOF_DIR}/insurance_fail_closed_board_report.md
${PROOF_DIR}/insurance_fail_closed_placement_result.json
${PROOF_DIR}/guidewire_within_authority_board_report.md
${PROOF_DIR}/guidewire_within_authority_placement_result.json
${PROOF_DIR}/guidewire_within_authority_cdr_payload.json
${PROOF_DIR}/limitations.md
EOF

echo "Risk leader proof pack ready:"
echo "  ${PROOF_DIR}"
echo "Start here:"
echo "  ${BRIEF}"
