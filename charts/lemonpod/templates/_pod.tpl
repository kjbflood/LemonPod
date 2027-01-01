{{/* The pod template, which is the same for all workload types. */}}
{{- define "lemonpod.podTemplate" -}}
{{- $faults := .Values.faults -}}
{{- $fullname := include "lemonpod.fullname" . -}}
{{- $image := printf "%s:%s" .Values.image.repository (default .Chart.AppVersion .Values.image.tag) -}}
metadata:
  {{- with .Values.podAnnotations }}
  annotations:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  labels:
    {{- mergeOverwrite (dict) .Values.podLabels (include "lemonpod.labels" . | fromYaml) | toYaml | nindent 4 }}
spec:
  serviceAccountName: {{ include "lemonpod.serviceAccountName" . }}
  automountServiceAccountToken: {{ has "rbac" $faults }}
  # Otherwise a Service named "lemonpod" adds its own LEMONPOD_ variables.
  enableServiceLinks: false
  terminationGracePeriodSeconds: {{ .Values.terminationGracePeriodSeconds | int64 }}
  {{- with .Values.imagePullSecrets }}
  imagePullSecrets:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  {{- with .Values.priorityClassName }}
  priorityClassName: {{ . }}
  {{- end }}
  {{- with .Values.podSecurityContext }}
  securityContext:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  {{- if has "init-crash" $faults }}
  initContainers:
    - name: init
      image: {{ $image | quote }}
      {{- with .Values.image.pullPolicy }}
      imagePullPolicy: {{ . }}
      {{- end }}
      args: [crash]
      {{- with .Values.securityContext }}
      securityContext:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .Values.resources }}
      resources:
        {{- toYaml . | nindent 8 }}
      {{- end }}
  {{- end }}
  containers:
    - name: lemonpod
      {{- if has "image-pull" $faults }}
      image: "{{ .Values.image.repository }}:this-tag-does-not-exist"
      {{- else }}
      image: {{ $image | quote }}
      {{- end }}
      {{- with .Values.image.pullPolicy }}
      imagePullPolicy: {{ . }}
      {{- end }}
      {{- if has "bad-command" $faults }}
      command: [/this-command-does-not-exist]
      {{- end }}
      env:
        {{- include "lemonpod.env" . | nindent 8 }}
      {{- with .Values.extraEnvFrom }}
      envFrom:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      ports:
        - name: http
          containerPort: {{ .Values.containerPort | int }}
      {{- if .Values.probes.startup.enabled }}
      startupProbe:
        {{- include "lemonpod.probe" (dict "path" "/startupz" "probe" .Values.probes.startup) | nindent 8 }}
      {{- end }}
      {{- if .Values.probes.liveness.enabled }}
      livenessProbe:
        {{- include "lemonpod.probe" (dict "path" "/healthz" "probe" .Values.probes.liveness) | nindent 8 }}
      {{- end }}
      {{- if .Values.probes.readiness.enabled }}
      readinessProbe:
        {{- include "lemonpod.probe" (dict "path" "/readyz" "probe" .Values.probes.readiness) | nindent 8 }}
      {{- end }}
      {{- $resources := deepCopy .Values.resources }}
      {{- if has "too-big" $faults }}
      {{- $resources = mergeOverwrite $resources (dict "requests" (dict "cpu" "10000") "limits" (dict "cpu" "10000")) }}
      {{- end }}
      {{- with $resources }}
      resources:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      {{- with .Values.securityContext }}
      securityContext:
        {{- toYaml . | nindent 8 }}
      {{- end }}
      volumeMounts:
        - name: tmp
          mountPath: /tmp
        {{- if include "lemonpod.persistent" . }}
        - name: data
          mountPath: /data
        {{- end }}
        {{- if has "missing-volume" $faults }}
        - name: missing
          mountPath: /missing
        {{- end }}
        {{- if has "pvc-pending" $faults }}
        - name: pending
          mountPath: /pending
        {{- end }}
        {{- with .Values.extraVolumeMounts }}
        {{- toYaml . | nindent 8 }}
        {{- end }}
  volumes:
    - name: tmp
      emptyDir:
        {{- if .Values.tmpSizeLimit }}
        sizeLimit: {{ .Values.tmpSizeLimit }}
        {{- else }} {}
        {{- end }}
    {{- if has "missing-volume" $faults }}
    - name: missing
      configMap:
        name: {{ $fullname }}-missing
    {{- end }}
    {{- if has "pvc-pending" $faults }}
    - name: pending
      persistentVolumeClaim:
        claimName: {{ $fullname }}-pending
    {{- end }}
    {{- with .Values.extraVolumes }}
    {{- toYaml . | nindent 4 }}
    {{- end }}
  {{- $nodeSelector := deepCopy .Values.nodeSelector }}
  {{- if has "unschedulable" $faults }}
  {{- $_ := set $nodeSelector "lemonpod/no-such-node" "true" }}
  {{- end }}
  {{- with $nodeSelector }}
  nodeSelector:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  {{- with .Values.tolerations }}
  tolerations:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  {{- with .Values.affinity }}
  affinity:
    {{- toYaml . | nindent 4 }}
  {{- end }}
  {{- with .Values.topologySpreadConstraints }}
  topologySpreadConstraints:
    {{- toYaml . | nindent 4 }}
  {{- end }}
{{- end -}}
