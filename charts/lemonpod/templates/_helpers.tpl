{{- define "lemonpod.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 52 | trimSuffix "-" -}}
{{- end -}}

{{/*
At most 52 characters, because Kubernetes adds a hash to a StatefulSet's name
to make a pod label, and labels stop at 63. Names that are cut get a hash, so
two long release names in one namespace can't end up the same.
*/}}
{{- define "lemonpod.fullname" -}}
{{- $name := .Values.fullnameOverride -}}
{{- if not $name -}}
{{- $chart := include "lemonpod.name" . -}}
{{- $name = ternary .Release.Name (printf "%s-%s" .Release.Name $chart) (contains $chart .Release.Name) -}}
{{- end -}}
{{- if gt (len $name) 52 -}}
{{- printf "%s-%s" ($name | trunc 43 | trimSuffix "-") (sha256sum $name | trunc 8) -}}
{{- else -}}
{{- $name -}}
{{- end -}}
{{- end -}}

{{- define "lemonpod.selectorLabels" -}}
app.kubernetes.io/name: {{ include "lemonpod.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "lemonpod.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{ include "lemonpod.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

{{- define "lemonpod.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default (include "lemonpod.fullname" .) .Values.serviceAccount.name -}}
{{- else -}}
{{- default "default" .Values.serviceAccount.name -}}
{{- end -}}
{{- end -}}

{{/*
Stops the install when the cluster does not offer the chosen workload type.
A real cluster lists each kind (apps/v1/Deployment). Rendering without a
cluster lists only group versions, so there the kind can't be checked.
*/}}
{{- define "lemonpod.checkType" -}}
{{- $apis := .Capabilities.APIVersions -}}
{{- $type := .Values.type -}}
{{- $listsKinds := $apis.Has "v1/Pod" -}}
{{- if or (not ($apis.Has "apps/v1")) (and $listsKinds (not ($apis.Has (printf "apps/v1/%s" $type)))) -}}
{{- $available := list -}}
{{- range list "Deployment" "DaemonSet" "StatefulSet" -}}
{{- if $apis.Has (printf "apps/v1/%s" .) -}}{{- $available = append $available . -}}{{- end -}}
{{- end -}}
{{- fail (printf "this cluster does not support the workload type %s (apps/v1). Types it supports: %s" $type (join ", " $available | default "none")) -}}
{{- end -}}
{{- end -}}

{{/* The failures that the chart causes. All others are passed to the container. */}}
{{- define "lemonpod.specFaults" -}}
image-pull config-error bad-command init-crash missing-volume unschedulable too-big pvc-pending
{{- end -}}

{{- define "lemonpod.env" -}}
{{- $containerFaults := list -}}
{{- $specFaults := splitList " " (include "lemonpod.specFaults" .) -}}
{{- range .Values.faults -}}
{{- if not (has . $specFaults) -}}{{- $containerFaults = append $containerFaults . -}}{{- end -}}
{{- end -}}
- name: LEMONPOD_LISTEN_PORT
  value: {{ .Values.containerPort | int | quote }}
- name: LEMONPOD_FAULTS
  value: {{ join "," $containerFaults | quote }}
{{- with .Values.timing.delay }}
- name: LEMONPOD_DELAY
  value: {{ . | quote }}
{{- end }}
{{- with .Values.timing.duration }}
- name: LEMONPOD_DURATION
  value: {{ . | quote }}
{{- end }}
{{- if .Values.timing.repeat }}
- name: LEMONPOD_REPEAT
  value: "true"
{{- end }}
{{- $settings := deepCopy .Values.settings -}}
{{- if and (include "lemonpod.persistent" .) (not $settings.diskPath) -}}
{{- $_ := set $settings "diskPath" "/data/lemonpod" -}}
{{- end -}}
{{- $names := dict
  "exitCode" "EXIT_CODE"
  "memoryRateMB" "MEMORY_RATE_MB"
  "memoryMaxMB" "MEMORY_MAX_MB"
  "cpuWorkers" "CPU_WORKERS"
  "diskPath" "DISK_PATH"
  "diskRateMB" "DISK_RATE_MB"
  "diskMaxMB" "DISK_MAX_MB"
  "httpStatus" "HTTP_STATUS"
  "errorRate" "ERROR_RATE"
  "latency" "LATENCY"
  "logRate" "LOG_RATE"
  "requiredEnv" "REQUIRED_ENV"
  "requiredFiles" "REQUIRED_FILES"
  "dependency" "DEPENDENCY"
  "writePath" "WRITE_PATH"
-}}
{{- range $key, $value := $settings }}
{{- if not (kindIs "invalid" $value) }}
- name: LEMONPOD_{{ get $names $key }}
  value: {{ ternary $value (int64 $value) (kindIs "string" $value) | quote }}
{{- end }}
{{- end }}
{{- if has "config-error" .Values.faults }}
- name: LEMONPOD_MISSING_CONFIG_MAP
  valueFrom:
    configMapKeyRef:
      name: {{ include "lemonpod.fullname" . }}-missing
      key: missing
{{- end }}
{{- with .Values.extraEnv }}
{{ toYaml . }}
{{- end }}
{{- end -}}

{{- define "lemonpod.persistent" -}}
{{- if and (eq .Values.type "StatefulSet") .Values.statefulSet.persistence.enabled -}}true{{- end -}}
{{- end -}}

{{- define "lemonpod.probe" -}}
httpGet:
  path: {{ .path }}
  port: http
{{- with omit .probe "enabled" }}
{{ toYaml . }}
{{- end }}
{{- end -}}
