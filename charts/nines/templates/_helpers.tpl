{{- define "nines.fullname" -}}
{{- if contains "nines" .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-nines" .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "nines.operatorName" -}}
{{- printf "%s-operator" (include "nines.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "nines.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" }}
app.kubernetes.io/part-of: nines
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end -}}

{{- define "nines.selector" -}}
app.kubernetes.io/name: nines
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "nines.collectorName" -}}
{{- printf "%s-collector" (include "nines.fullname" .) | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "nines.collectorSelector" -}}
app.kubernetes.io/name: nines-collector
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "nines.operatorSelector" -}}
app.kubernetes.io/name: nines-operator
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end -}}

{{- define "nines.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default (include "nines.fullname" .) .Values.serviceAccount.name -}}
{{- else -}}
{{- default "default" .Values.serviceAccount.name -}}
{{- end -}}
{{- end -}}

{{- define "nines.credentialsSecret" -}}
{{- default (printf "%s-credentials" (include "nines.fullname" .)) .Values.credentials.existingSecret -}}
{{- end -}}

{{/* An image reference: repository, then the digest or tag (default appVersion). */}}
{{- define "nines.image" -}}
{{- $image := index . 0 -}}
{{- $root := index . 1 -}}
{{- if $image.digest -}}
{{- printf "%s@%s" $image.repository $image.digest -}}
{{- else -}}
{{- printf "%s:%s" $image.repository (default $root.Chart.AppVersion $image.tag) -}}
{{- end -}}
{{- end -}}

{{- define "nines.publicURL" -}}
{{- if .Values.publicURL -}}
{{- .Values.publicURL | trimSuffix "/" -}}
{{- else if .Values.ingress.enabled -}}
{{- printf "%s://%s" (ternary "http" "https" .Values.ingress.plainHTTP) .Values.ingress.host -}}
{{- else -}}
http://127.0.0.1:8080
{{- end -}}
{{- end -}}

{{/* OpenTelemetry environment for a container; the argument is (list service root). */}}
{{- define "nines.telemetryEnv" -}}
{{- $service := index . 0 -}}
{{- $root := index . 1 -}}
- name: OTEL_SERVICE_NAME
  value: {{ $service }}
- name: K8S_POD_NAME
  valueFrom:
    fieldRef:
      fieldPath: metadata.name
- name: OTEL_RESOURCE_ATTRIBUTES
  value: {{ include "nines.resourceAttributes" $root | quote }}
{{- with $root.Values.telemetry.otlpEndpoint }}
- name: OTEL_EXPORTER_OTLP_ENDPOINT
  value: {{ . | quote }}
{{- end }}
{{- with $root.Values.telemetry.prometheus }}
{{- if .enabled }}
- name: OTEL_METRICS_EXPORTER
  value: {{ ternary "otlp,prometheus" "prometheus" (ne $root.Values.telemetry.otlpEndpoint "") | quote }}
- name: OTEL_EXPORTER_PROMETHEUS_HOST
  value: "0.0.0.0"
- name: OTEL_EXPORTER_PROMETHEUS_PORT
  value: {{ .port | quote }}
{{- end }}
{{- end }}
{{- end -}}

{{- define "nines.metricsPort" -}}
{{- if .Values.telemetry.prometheus.enabled }}
- name: metrics
  containerPort: {{ .Values.telemetry.prometheus.port }}
{{- end }}
{{- end -}}

{{- define "nines.resourceAttributes" -}}
{{- $attrs := list (printf "k8s.namespace.name=%s" .Release.Namespace) "k8s.pod.name=$(K8S_POD_NAME)" -}}
{{- range $key, $value := .Values.telemetry.resourceAttributes -}}
{{- $attrs = append $attrs (printf "%s=%s" $key $value) -}}
{{- end -}}
{{- join "," $attrs -}}
{{- end -}}

{{- define "nines.restrictedContainer" -}}
allowPrivilegeEscalation: false
readOnlyRootFilesystem: true
capabilities:
  drop: [ALL]
{{- end -}}

{{- define "nines.restrictedPod" -}}
runAsNonRoot: true
runAsUser: 65532
runAsGroup: 65532
fsGroup: 65532
seccompProfile:
  type: RuntimeDefault
{{- end -}}

{{/* Settings the server and its collectors must share: databases, tenants,
     identity and saved connections. */}}
{{- define "nines.serverEnv" -}}
- name: DATABASE_URL
  valueFrom:
    secretKeyRef:
      name: {{ .Values.database.existingSecret }}
      key: {{ .Values.database.key }}
- name: NINES_PUBLIC_URL
  value: {{ include "nines.publicURL" . | quote }}
- name: NINES_BOOTSTRAP_PASSWORD
  valueFrom:
    secretKeyRef:
      name: {{ include "nines.credentialsSecret" . }}
      key: NINES_BOOTSTRAP_PASSWORD
      # Only local accounts with a bootstrap user need it.
      optional: {{ ne .Values.credentials.existingSecret "" }}
{{- with .Values.features }}
- name: NINES_FEATURES
  value: {{ . | quote }}
{{- end }}
{{- if .Values.auth.config }}
- name: AUTH_CONFIG_FILE
  value: /etc/nines/auth.yaml
{{- end }}
{{- if .Values.tenants.config }}
- name: TENANTS_FILE
  value: /etc/nines/tenants.yaml
{{- end }}
{{- with .Values.connections.allowedHosts }}
- name: NINES_SOURCE_HOSTS
  value: {{ join "," . | quote }}
- name: NINES_SOURCE_ENCRYPTION_KEY
  valueFrom:
    secretKeyRef:
      name: {{ include "nines.credentialsSecret" $ }}
      key: NINES_SOURCE_ENCRYPTION_KEY
{{- end }}
{{- with .Values.extraEnv }}
{{- toYaml . | nindent 0 }}
{{- end }}
{{- end -}}
