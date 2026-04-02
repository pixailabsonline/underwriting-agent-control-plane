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

POLICY_PORT="${POLICY_PORT:-18081}"
TOOL_PORT="${TOOL_PORT:-18082}"
POLICY_ENDPOINT="${POLICY_ENDPOINT:-http://127.0.0.1:${POLICY_PORT}}"
TOOL_ENDPOINT="${TOOL_ENDPOINT:-http://127.0.0.1:${TOOL_PORT}}"
LLM_ENDPOINT="${LLM_ENDPOINT:-http://localhost:8000/v1/chat/completions}"
LLM_MODEL="${LLM_MODEL:-controltower-demo-model}"
HTTP_TIMEOUT_SECONDS="${HTTP_TIMEOUT_SECONDS:-30}"
INLINE_CONTROL_SERVICES="${INLINE_CONTROL_SERVICES:-0}"

LOG_DIR="${ROOT_DIR}/results/controltower/agentic-harness/logs"
mkdir -p "${LOG_DIR}"
MOCK_LOG="${LOG_DIR}/mock_services.log"

cleanup() {
  if [[ -n "${MOCK_PID:-}" ]] && kill -0 "${MOCK_PID}" 2>/dev/null; then
    kill "${MOCK_PID}" >/dev/null 2>&1 || true
    wait "${MOCK_PID}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

wait_for_health() {
  local url="$1"
  local name="$2"
  local max_attempts=40
  local attempt=1
  while [[ ${attempt} -le ${max_attempts} ]]; do
    if curl -s "${url}" >/dev/null; then
      return 0
    fi
    sleep 0.5
    attempt=$((attempt + 1))
  done
  echo "Timed out waiting for ${name} at ${url}"
  echo "Mock service logs: ${MOCK_LOG}"
  return 1
}

if [[ "${INLINE_CONTROL_SERVICES}" != "1" ]]; then
  echo "Starting mock policy/tool services..."
  (
    cd "${ROOT_DIR}/agentic-harness"
    go run ./mock_services -policy-port "${POLICY_PORT}" -tool-port "${TOOL_PORT}" >"${MOCK_LOG}" 2>&1
  ) &
  MOCK_PID=$!

  if ! wait_for_health "${POLICY_ENDPOINT}/healthz" "policy service" || ! wait_for_health "${TOOL_ENDPOINT}/healthz" "tool service"; then
    echo "Falling back to inline control services mode."
    INLINE_CONTROL_SERVICES="1"
    cleanup
  fi
else
  echo "Running with inline control services mode."
fi

echo "Running agentic risk scenarios..."
RUNNER_ARGS=(
  --llm-endpoint "${LLM_ENDPOINT}"
  --llm-model "${LLM_MODEL}"
  --policy-endpoint "${POLICY_ENDPOINT}"
  --tool-endpoint "${TOOL_ENDPOINT}"
  --http-timeout-seconds "${HTTP_TIMEOUT_SECONDS}"
)

if [[ "${SKIP_LLM:-0}" == "1" ]]; then
  RUNNER_ARGS+=(--skip-llm)
fi

if [[ "${INLINE_CONTROL_SERVICES}" == "1" ]]; then
  RUNNER_ARGS+=(--inline-control-services)
fi

if [[ -n "${BEARER_TOKEN:-}" ]]; then
  RUNNER_ARGS+=(--bearer-token "${BEARER_TOKEN}")
fi

RUNNER_ARGS+=("$@")

(
  cd "${ROOT_DIR}/agentic-harness"
  go run ./run_scenarios "${RUNNER_ARGS[@]}"
)

echo "Agentic risk harness finished."
