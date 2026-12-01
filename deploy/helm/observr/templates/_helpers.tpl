{{- define "observr.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "observr.fullname" -}}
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

{{- define "observr.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "observr.labels" -}}
helm.sh/chart: {{ include "observr.chart" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: observr
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}

{{- define "observr.componentLabels" -}}
{{ include "observr.labels" .root }}
app.kubernetes.io/name: {{ include "observr.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{- define "observr.componentSelector" -}}
app.kubernetes.io/name: {{ include "observr.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
app.kubernetes.io/component: {{ .component }}
{{- end }}

{{- define "observr.secretName" -}}
{{- if .Values.secrets.existingSecret }}
{{- .Values.secrets.existingSecret }}
{{- else }}
{{- printf "%s-secrets" (include "observr.fullname" .) }}
{{- end }}
{{- end }}

{{- define "observr.postgresHost" -}}
{{- if .Values.databases.enabled }}
{{- printf "%s-postgres" (include "observr.fullname" .) }}
{{- else }}
{{- .Values.externalDatabases.postgres.host }}
{{- end }}
{{- end }}

{{- define "observr.clickhouseHost" -}}
{{- if .Values.databases.enabled }}
{{- printf "%s-clickhouse" (include "observr.fullname" .) }}
{{- else }}
{{- .Values.externalDatabases.clickhouse.host }}
{{- end }}
{{- end }}

{{- define "observr.redisHost" -}}
{{- if .Values.databases.enabled }}
{{- printf "%s-redis" (include "observr.fullname" .) }}
{{- else }}
{{- .Values.externalDatabases.redis.host }}
{{- end }}
{{- end }}
