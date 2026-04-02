#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SCENARIO_DIR="${ROOT_DIR}/agentic-harness/scenarios_insurance_claims"
TIMESTAMP="$(date -u +"%Y%m%dT%H%M%SZ")"
OUTPUT_DIR="${ROOT_DIR}/results/controltower/insurance-demo/${TIMESTAMP}"

mkdir -p "${OUTPUT_DIR}"

echo "Running insurance authority demo scenarios..."
"${ROOT_DIR}/scripts/run_agentic_risk_harness.sh" \
  --scenario-dir "${SCENARIO_DIR}" \
  --output-dir "${OUTPUT_DIR}" \
  "$@"

echo "Insurance authority demo complete."
echo "Pack summary: ${OUTPUT_DIR}/pack_summary.md"
echo "Review scenario reports under: ${OUTPUT_DIR}"
