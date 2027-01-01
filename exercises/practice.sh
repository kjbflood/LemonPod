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
  local name=$1; shift
  helm upgrade --install "$name" "$chart" -n "$namespace" --create-namespace "$@" >/dev/null
}

start() {
  local number=$1; shift
  local healthy_first=false database=false faults=()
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
    12) healthy_first=true; faults=(--set 'faults={crash}' --set timing.delay=40s) ;;
    13) faults=(--set 'faults={complete}' --set timing.delay=10s) ;;
    14) faults=(--set 'faults={disk}' --set settings.diskMaxMB=400 --set settings.diskRateMB=10) ;;
    15) healthy_first=true; faults=(--set 'faults={hang}' --set timing.delay=45s) ;;
    16) healthy_first=true; faults=(--set 'faults={ignore-sigterm}') ;;
    17) healthy_first=true; faults=(--set 'faults={log-spam}' --set settings.logRate=200) ;;
    18) database=true; faults=(--set 'faults={dependency}' --set settings.dependency=db:5432) ;;
    19) faults=(--set 'faults={permission}' --set settings.writePath=/var/lib/shop.lock) ;;
    20) faults=(--set 'faults={rbac}') ;;
    21) faults=(--set 'faults={bad-command}') ;;
    22) healthy_first=true; faults=(--set 'faults={init-crash}') ;;
    23) faults=(--set 'faults={missing-volume}') ;;
    24) faults=(--set 'faults={unschedulable}') ;;
    25) faults=(--set 'faults={pvc-pending}') ;;
    *) usage ;;
  esac

  echo "Starting exercise $number in namespace $namespace of $(kubectl config current-context)."
  stop
  if $database; then
    deploy db --set service.port=5432 "$@" # a healthy LemonPod stands in for it
  fi
  if $healthy_first; then
    deploy "$release" "$@"
    kubectl rollout status "deployment/$release-lemonpod" -n "$namespace" --timeout=2m >/dev/null
  fi
  deploy "$release" "${faults[@]}" "$@"
  echo "Ready. Give it two minutes, then start from the symptom."
}

case ${1:-} in
  start) [ $# -ge 2 ] || usage; shift; start "$@" ;;
  stop) stop; echo "Removed namespace $namespace." ;;
  *) usage ;;
esac
