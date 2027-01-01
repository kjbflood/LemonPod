#!/usr/bin/env bash
# Starts and stops the practice exercises in the current kubectl context.
# Usage: exercises/practice.sh start <number> [helm arguments...]
#        exercises/practice.sh stop
# Reading further spoils the exercises: the faults are listed below.
set -euo pipefail

namespace=lemonpod-practice
release=shop
chart="$(cd "$(dirname "$0")/.." && pwd)/charts/lemonpod"

usage() { sed -n '2,4s/^# //p' "$0"; exit 64; }

stop() { kubectl delete namespace "$namespace" --ignore-not-found --wait >/dev/null; }

deploy() {
  helm upgrade --install "$release" "$chart" -n "$namespace" --create-namespace "$@" >/dev/null
}

start() {
  local number=$1; shift
  local healthy_first=false faults=()
  case $number in
    1|01) faults=(--set 'faults={missing-config}') ;;
    2|02) faults=(--set 'faults={oom}' --set settings.memoryMaxMB=200 --set settings.memoryRateMB=5) ;;
    3|03) healthy_first=true; faults=(--set 'faults={image-pull}') ;;
    4|04) healthy_first=true; faults=(--set 'faults={readiness}' --set timing.delay=30s) ;;
    5|05) healthy_first=true; faults=(--set 'faults={liveness}' --set timing.delay=45s) ;;
    6|06) faults=(--set 'faults={startup}' --set timing.duration=60s) ;;
    7|07) faults=(--set 'faults={config-error}') ;;
    8|08) faults=(--set 'faults={too-big}') ;;
    9|09) faults=(--set 'faults={cpu}') ;;
    10) healthy_first=true; faults=(--set 'faults={http-error}' --set settings.httpStatus=503 --set settings.errorRate=50) ;;
    11) healthy_first=true; faults=(--set 'faults={http-latency}' --set settings.latency=3s) ;;
    *) usage ;;
  esac

  echo "Starting exercise $number in namespace $namespace of $(kubectl config current-context)."
  stop
  if $healthy_first; then
    deploy "$@"
    kubectl rollout status "deployment/$release-lemonpod" -n "$namespace" --timeout=2m >/dev/null
  fi
  deploy "${faults[@]}" "$@"
  echo "Ready. Give it two minutes, then start from the symptom."
}

case ${1:-} in
  start) [ $# -ge 2 ] || usage; shift; start "$@" ;;
  stop) stop; echo "Removed namespace $namespace." ;;
  *) usage ;;
esac
