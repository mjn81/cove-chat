{{- define "cove.name" -}}
{{- if contains "cove" .Release.Name -}}
{{- .Release.Name | trunc 50 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-cove" .Release.Name | trunc 50 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "cove.secretName" -}}
{{- if .Values.existingSecret -}}
{{- .Values.existingSecret -}}
{{- else -}}
{{- include "cove.name" . -}}
{{- end -}}
{{- end -}}

{{- define "cove.labels" -}}
app.kubernetes.io/name: cove
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "cove.config" -}}
[server]
domain = {{ .Values.config.domain | quote }}
http_port = 4000
frontend_origin = {{ .Values.config.publicURL | quote }}
trust_proxy_headers = {{ .Values.config.trustProxyHeaders }}

[database]
driver = "postgres"

[storage]
backend = "s3"

[storage.s3]
endpoint = {{ .Values.config.s3.endpoint | quote }}
bucket = {{ .Values.config.s3.bucket | quote }}
region = {{ .Values.config.s3.region | quote }}
use_ssl = {{ .Values.config.s3.useSSL }}
prefix = {{ .Values.config.s3.prefix | quote }}

[voice]
mode = {{ .Values.config.voice.mode | quote }}
webrtc_port_min = {{ .Values.config.voice.webrtcPortMin }}
webrtc_port_max = {{ .Values.config.voice.webrtcPortMax }}
public_ip = {{ .Values.config.voice.publicIP | quote }}
embedded_turn_enabled = {{ .Values.config.voice.turnEnabled }}
embedded_turn_port = {{ .Values.config.voice.turnPort }}
{{ .Values.config.extra }}
{{- end -}}
