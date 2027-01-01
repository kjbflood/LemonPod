#!/usr/bin/env bash
# Renders the chart without a cluster and checks the results.
# Usage: tests/render.sh   (set HELM to use another helm binary)
set -uo pipefail
cd "$(dirname "$0")/.."
helm=${HELM:-helm}
failed=0

render() { "$helm" template "${release:-demo}" . --kube-version 1.33.0 "$@" 2>&1; }
# check <description> <expected text> <helm arguments...>
check() {
  local name=$1 want=$2; shift 2
  local out; out=$(render "$@")
  if grep -qF -- "$want" <<<"$out"; then echo "ok    $name"; else
    echo "FAIL  $name: no '$want' in:"; head -5 <<<"$out"; failed=1; fi
}

"$helm" lint . --strict --kube-version 1.33.0 >/dev/null || { echo "FAIL  lint"; failed=1; }

for type in Deployment DaemonSet StatefulSet; do
  check "renders a $type" "kind: $type" --set type=$type
  check "offers $type" "kind: $type" --set type=$type --api-versions v1/Pod --api-versions apps/v1/$type
done
for file in examples/*.yaml; do check "$file" "kind: $(sed -n 's/^type: //p' "$file")" -f "$file"; done

check "rejects a type the cluster lacks" "does not support the workload type DaemonSet (apps/v1). Types it supports: Deployment" \
  --set type=DaemonSet --api-versions v1/Pod --api-versions apps/v1/Deployment
check "rejects an unknown type" "/type" --set type=CronJob
check "rejects an unknown failure" "/faults/0" --set 'faults={crsh}'
check "rejects an unknown value" "replicaCount" --set replicaCount=2
check "rejects repeat without timing" "/timing" --set timing.repeat=true

check "passes container failures on" 'value: "crash,cpu"' --set 'faults={crash,image-pull,cpu}'
check "writes large numbers in full" 'value: "10000000"' -f - <<<'settings: {memoryMaxMB: 10000000}'
check "keeps a zero setting" 'value: "0"' --set settings.exitCode=0
check "mounts the token for rbac" "automountServiceAccountToken: true" --set 'faults={rbac}'
check "has no token otherwise" "automountServiceAccountToken: false"

# Two long release names that differ only at the end keep different names.
long=$(printf 'a%.0s' {1..50})
one=$(release=${long}-x render | grep -m1 '^  name:'); two=$(release=${long}-y render | grep -m1 '^  name:')
if [[ $one != "$two" && ${#one} -le 60 ]]; then echo "ok    long names stay apart"; else echo "FAIL  long names: $one $two"; failed=1; fi

exit $failed
