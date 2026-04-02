#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
EXAMPLE_DIR="${ROOT_DIR}/controltower/examples"
OUT_DIR="${ROOT_DIR}/results/controltower"

export GOCACHE="${GOCACHE:-/tmp/go-build-cache}"
export GOMODCACHE="${GOMODCACHE:-/tmp/go-mod-cache}"

mkdir -p "${GOCACHE}" "${GOMODCACHE}"
mkdir -p "${OUT_DIR}"

echo "Running D0-D3 classification examples..."
printf "| Scenario | Status | Level | Computed | Evidence | Bind | HardStop | Red Flags | Missing Controls |\n"
printf "|---|---|---|---|---|---|---|---:|---:|\n"

for scenario in "${EXAMPLE_DIR}"/*.json; do
  name="$(basename "${scenario}" .json)"
  output_file="${OUT_DIR}/${name}.json"

  result="$(cd "${ROOT_DIR}/controltower" && go run . -input "${scenario}" -output "${output_file}")"

  status="$(printf '%s\n' "${result}" | jq -r '.classification_status')"
  level="$(printf '%s\n' "${result}" | jq -r '.level')"
  computed="$(printf '%s\n' "${result}" | jq -r '.computed_level')"
  evidence_status="$(printf '%s\n' "${result}" | jq -r '.evidence.status')"
  bind_decision="$(printf '%s\n' "${result}" | jq -r '.binding_decision.decision')"
  hard_stop="$(printf '%s\n' "${result}" | jq -r '.binding_decision.hard_stop')"
  red_flags="$(printf '%s\n' "${result}" | jq -r '.red_flags | length')"
  missing_controls="$(printf '%s\n' "${result}" | jq -r '.missing_controls | length')"

  printf "| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n" \
    "${name}" "${status}" "${level}" "${computed}" "${evidence_status}" "${bind_decision}" "${hard_stop}" "${red_flags}" "${missing_controls}"
done

echo
echo "Saved outputs in ${OUT_DIR}"
