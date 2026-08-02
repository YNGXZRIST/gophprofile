{{/*
Expand the name of the chart.
*/}}
{{- define "avatars.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
We truncate at 63 chars because some Kubernetes name fields are limited to this (by the DNS naming spec).
If release name contains chart name it will be used as a full name.
*/}}
{{- define "avatars.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "avatars.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "avatars.labels" -}}
helm.sh/chart: {{ include "avatars.chart" . }}
{{ include "avatars.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "avatars.selectorLabels" -}}
app.kubernetes.io/name: {{ include "avatars.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Name of the secret holding application credentials.
*/}}
{{- define "avatars.secretName" -}}
{{- default (printf "%s-secrets" (include "avatars.fullname" .)) .Values.secrets.name }}
{{- end }}

{{/*
Name of the application config map.
*/}}
{{- define "avatars.configMapName" -}}
{{- printf "%s-config" (include "avatars.fullname" .) }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "avatars.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "avatars.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}
