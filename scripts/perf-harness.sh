#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/.tmp/perf-harness"
BENCH_COUNT="${PERF_BENCH_COUNT:-5}"
BENCH_TIME="${PERF_BENCHTIME:-100x}"

mkdir -p "${OUT_DIR}"

STAMP="$(date -u +%Y%m%dT%H%M%SZ)"
REPORT_FILE="${OUT_DIR}/perf-harness-${STAMP}.txt"

echo "running performance harness"
echo "report: ${REPORT_FILE}"

{
  echo "# remcode perf harness"
  echo "timestamp_utc=${STAMP}"
  echo "go_version=$(go version)"
  echo "bench_count=${BENCH_COUNT}"
  echo "bench_time=${BENCH_TIME}"
  echo
  echo "## on-demand latency benchmarks"
  (
    cd "${ROOT_DIR}"
    go test ./apps/agent-cli/internal/runtime -run '^$' -bench 'BenchmarkOnDemand(FirstConnectLatency|WarmIdleReuseLatency)$' -benchmem -count "${BENCH_COUNT}" -benchtime "${BENCH_TIME}"
  )
  echo
  echo "## relay throughput benchmark"
  (
    cd "${ROOT_DIR}"
    go test ./apps/relay/internal/relay -run '^$' -bench 'BenchmarkDataForwarderThroughput$' -benchmem -count "${BENCH_COUNT}" -benchtime "${BENCH_TIME}"
  )
} | tee "${REPORT_FILE}"

echo
echo "performance harness completed"
