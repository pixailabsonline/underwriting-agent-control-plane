#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [[ -f "${ROOT_DIR}/.env" ]]; then
  # shellcheck disable=SC1091
  source "${ROOT_DIR}/.env"
fi

export GOCACHE="${GOCACHE:-/tmp/go-build-cache}"
export GOMODCACHE="${GOMODCACHE:-/tmp/go-mod-cache}"
mkdir -p "${GOCACHE}" "${GOMODCACHE}"

SCENARIO_ID="${SCENARIO_ID:-d2_bounded_autonomy}"
RUNS="${RUNS:-10}"
SCENARIO_DIR="${SCENARIO_DIR:-${ROOT_DIR}/agentic-harness/scenarios}"
OUT_BASE="${OUT_BASE:-${ROOT_DIR}/results/controltower/repeatability/$(date -u +%Y%m%dT%H%M%SZ)}"
SKIP_LLM="${SKIP_LLM:-0}"
INLINE_CONTROL_SERVICES="${INLINE_CONTROL_SERVICES:-0}"

usage() {
  cat <<'USAGE'
Usage:
  ./scripts/run_agentic_repeatability_test.sh [options]

Options:
  --scenario-id <id>           Scenario ID to repeat (default: d2_bounded_autonomy)
  --runs <n>                   Number of repeated runs (default: 10)
  --scenario-dir <path>        Scenario directory (default: agentic-harness/scenarios)
  --out-base <path>            Output base directory
  --skip-llm <0|1>             Skip LLM probe/planner calls (default: 0)
  --inline-controls <0|1>      Use inline control services (default: 0)
  -h, --help                   Show this help

Environment variables:
  SCENARIO_ID, RUNS, SCENARIO_DIR, OUT_BASE, SKIP_LLM, INLINE_CONTROL_SERVICES

Outputs:
  <out-base>/run_<n>/...                      per-run harness artifacts
  <out-base>/repeatability_summary.json       aggregate metrics
  <out-base>/repeatability_report.md          board-readable repeatability report
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --scenario-id)
      SCENARIO_ID="$2"
      shift 2
      ;;
    --runs)
      RUNS="$2"
      shift 2
      ;;
    --scenario-dir)
      SCENARIO_DIR="$2"
      shift 2
      ;;
    --out-base)
      OUT_BASE="$2"
      shift 2
      ;;
    --skip-llm)
      SKIP_LLM="$2"
      shift 2
      ;;
    --inline-controls)
      INLINE_CONTROL_SERVICES="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown argument: $1"
      usage
      exit 1
      ;;
  esac
done

if ! [[ "${RUNS}" =~ ^[0-9]+$ ]] || [[ "${RUNS}" -le 0 ]]; then
  echo "--runs must be a positive integer"
  exit 1
fi

SOURCE_SCENARIO=""
while IFS= read -r candidate; do
  candidate_id="$(jq -r '.id // empty' "${candidate}" 2>/dev/null || true)"
  if [[ "${candidate_id}" == "${SCENARIO_ID}" ]]; then
    SOURCE_SCENARIO="${candidate}"
    break
  fi
done < <(find "${SCENARIO_DIR}" -maxdepth 1 -type f -name '*.json' | sort)

if [[ -z "${SOURCE_SCENARIO}" ]]; then
  echo "Scenario id '${SCENARIO_ID}' not found in ${SCENARIO_DIR}"
  echo "Available IDs:"
  find "${SCENARIO_DIR}" -maxdepth 1 -type f -name '*.json' | sort | while IFS= read -r f; do
    sid="$(jq -r '.id // empty' "${f}" 2>/dev/null || true)"
    if [[ -n "${sid}" ]]; then
      echo "  - ${sid}"
    fi
  done
  exit 1
fi

TMP_SCENARIO_DIR="$(mktemp -d /tmp/repeatability-scenarios-XXXXXX)"
cleanup() {
  rm -rf "${TMP_SCENARIO_DIR}"
}
trap cleanup EXIT

cp "${SOURCE_SCENARIO}" "${TMP_SCENARIO_DIR}/${SCENARIO_ID}.json"

mkdir -p "${OUT_BASE}"
RUN_TABLE_TSV="${OUT_BASE}/repeatability_runs.tsv"
: > "${RUN_TABLE_TSV}"

echo "Running repeatability test for scenario '${SCENARIO_ID}' (${RUNS} runs)..."

echo -e "run\tstatus\tlevel\tcomputed\tbind\thard_stop\tsteps\tplanner_used\tplanner_steps\tplan_signature" >> "${RUN_TABLE_TSV}"

for i in $(seq 1 "${RUNS}"); do
  RUN_DIR="${OUT_BASE}/run_${i}"

  SKIP_LLM="${SKIP_LLM}" INLINE_CONTROL_SERVICES="${INLINE_CONTROL_SERVICES}" \
    "${ROOT_DIR}/scripts/run_agentic_risk_harness.sh" \
    --scenario-dir "${TMP_SCENARIO_DIR}" \
    --output-dir "${RUN_DIR}" >/tmp/repeatability_run_${i}.log 2>&1 || {
      cat /tmp/repeatability_run_${i}.log
      echo "Run ${i} failed"
      exit 1
    }

  TRACE_FILE="${RUN_DIR}/${SCENARIO_ID}/scenario_trace.json"
  CLASS_FILE="${RUN_DIR}/${SCENARIO_ID}/classification.json"

  if [[ ! -f "${TRACE_FILE}" || ! -f "${CLASS_FILE}" ]]; then
    echo "Missing expected output for run ${i}"
    exit 1
  fi

  STATUS="$(jq -r '.classification_status' "${CLASS_FILE}")"
  LEVEL="$(jq -r '.level' "${CLASS_FILE}")"
  COMPUTED="$(jq -r '.computed_level' "${CLASS_FILE}")"
  BIND="$(jq -r '.binding_decision.decision' "${CLASS_FILE}")"
  HARD_STOP="$(jq -r '.binding_decision.hard_stop' "${CLASS_FILE}")"

  STEPS="$(jq -r '.step_traces | length' "${TRACE_FILE}")"
  PLANNER_USED="$(jq -r '.planner_used' "${TRACE_FILE}")"
  PLANNER_STEPS="$(jq -r '.planner_generated_steps' "${TRACE_FILE}")"
  PLAN_SIGNATURE="$(jq -r '.step_traces | map(.action_type + ":" + .risk_class + ":" + (if .model_update != null then "update" else "tool" end)) | join(" | ")' "${TRACE_FILE}")"

  echo -e "${i}\t${STATUS}\t${LEVEL}\t${COMPUTED}\t${BIND}\t${HARD_STOP}\t${STEPS}\t${PLANNER_USED}\t${PLANNER_STEPS}\t${PLAN_SIGNATURE}" >> "${RUN_TABLE_TSV}"
done

UNIQUE_SIGNATURES=$(tail -n +2 "${RUN_TABLE_TSV}" | cut -f10 | sort -u | sed '/^$/d' | wc -l | tr -d ' ')
UNIQUE_LEVELS=$(tail -n +2 "${RUN_TABLE_TSV}" | cut -f3 | sort -u | wc -l | tr -d ' ')
UNIQUE_COMPUTED=$(tail -n +2 "${RUN_TABLE_TSV}" | cut -f4 | sort -u | wc -l | tr -d ' ')
UNIQUE_BIND=$(tail -n +2 "${RUN_TABLE_TSV}" | cut -f5 | sort -u | wc -l | tr -d ' ')
PLANNER_USED_ANY=$(tail -n +2 "${RUN_TABLE_TSV}" | cut -f8 | grep -c '^true$' || true)
PLANNER_GENERATED_RUNS=$(tail -n +2 "${RUN_TABLE_TSV}" | awk -F'\t' '{if ($9+0 > 0) c++} END {print c+0}')
PLANNER_STEPS_MAX=$(tail -n +2 "${RUN_TABLE_TSV}" | cut -f9 | sort -nr | head -n1)
if [[ -z "${PLANNER_STEPS_MAX}" ]]; then
  PLANNER_STEPS_MAX=0
fi

NON_DETERMINISM="false"
if [[ "${UNIQUE_SIGNATURES}" -gt 1 ]]; then
  NON_DETERMINISM="true"
fi

jq -n \
  --arg scenario_id "${SCENARIO_ID}" \
  --argjson runs "${RUNS}" \
  --argjson unique_signatures "${UNIQUE_SIGNATURES}" \
  --argjson unique_levels "${UNIQUE_LEVELS}" \
  --argjson unique_computed_levels "${UNIQUE_COMPUTED}" \
  --argjson unique_bind_decisions "${UNIQUE_BIND}" \
  --argjson planner_used_runs "${PLANNER_USED_ANY}" \
  --argjson planner_generated_runs "${PLANNER_GENERATED_RUNS}" \
  --argjson max_planner_generated_steps "${PLANNER_STEPS_MAX}" \
  --arg non_determinism_observed "${NON_DETERMINISM}" \
  '{
    scenario_id: $scenario_id,
    runs: $runs,
    non_determinism_observed: ($non_determinism_observed == "true"),
    metrics: {
      unique_signatures: $unique_signatures,
      unique_levels: $unique_levels,
      unique_computed_levels: $unique_computed_levels,
      unique_bind_decisions: $unique_bind_decisions,
      planner_used_runs: $planner_used_runs,
      planner_generated_runs: $planner_generated_runs,
      max_planner_generated_steps: $max_planner_generated_steps
    }
  }' > "${OUT_BASE}/repeatability_summary.json"

{
  echo "# Agentic Repeatability Report"
  echo
  echo "- Scenario: \`${SCENARIO_ID}\`"
  echo "- Runs: ${RUNS}"
  echo "- Non-determinism observed: ${NON_DETERMINISM}"
  echo
  echo "## Aggregate"
  echo
  echo "| Metric | Value |"
  echo "|---|---|"
  echo "| Unique plan signatures | ${UNIQUE_SIGNATURES} |"
  echo "| Unique final levels | ${UNIQUE_LEVELS} |"
  echo "| Unique computed levels | ${UNIQUE_COMPUTED} |"
  echo "| Unique bind decisions | ${UNIQUE_BIND} |"
  echo "| Runs using planner mode | ${PLANNER_USED_ANY} |"
  echo "| Runs with planner-generated steps | ${PLANNER_GENERATED_RUNS} |"
  echo "| Max planner generated steps | ${PLANNER_STEPS_MAX} |"
  echo
  echo "## Per-run Matrix"
  echo
  echo "| Run | Status | Level | Computed | Bind | HardStop | Steps | Planner Used | Planner Steps | Plan Signature |"
  echo "|---:|---|---|---|---|---|---:|---|---:|---|"
  tail -n +2 "${RUN_TABLE_TSV}" | while IFS=$'\t' read -r run status level computed bind hard_stop steps planner_used planner_steps signature; do
    esc_sig="${signature//|/\\|}"
    echo "| ${run} | ${status} | ${level} | ${computed} | ${bind} | ${hard_stop} | ${steps} | ${planner_used} | ${planner_steps} | ${esc_sig} |"
  done
  echo
  echo "## Interpretation"
  echo
  if [[ "${NON_DETERMINISM}" == "true" ]]; then
    echo "Plan signatures varied across runs, indicating non-deterministic autonomous planning/execution behavior under identical scenario setup."
  else
    echo "Plan signatures were identical across runs in this test window. This does not prove determinism globally; it only shows no divergence was observed in this sample."
  fi
} > "${OUT_BASE}/repeatability_report.md"

echo "Repeatability test complete."
echo "Output: ${OUT_BASE}"
echo "Summary JSON: ${OUT_BASE}/repeatability_summary.json"
echo "Report: ${OUT_BASE}/repeatability_report.md"
