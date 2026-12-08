{{/* Chart name, overridable with nameOverride. */}}
{{- define "caddy-gateway.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{/* Fully qualified app name. */}}
{{- define "caddy-gateway.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $name := include "caddy-gateway.name" . -}}
{{- if contains $name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{/* Namespace the controller runs in. */}}
{{- define "caddy-gateway.namespace" -}}
{{- default .Release.Namespace .Values.namespace.name -}}
{{- end -}}

{{/* Namespaced object names used by the upstream example manifests. */}}
{{- define "caddy-gateway.serviceAccountName" -}}
{{- if .Values.serviceAccount.create -}}
{{- default "caddy-gateway" .Values.serviceAccount.name -}}
{{- else -}}
{{- default "default" .Values.serviceAccount.name -}}
{{- end -}}
{{- end -}}

{{- define "caddy-gateway.clusterRoleName" -}}
{{- printf "%s:%s" (include "caddy-gateway.namespace" .) (include "caddy-gateway.serviceAccountName" .) -}}
{{- end -}}

{{/* Image reference: registry/repository:tag. */}}
{{- define "caddy-gateway.image" -}}
{{- $tag := default .Chart.AppVersion .Values.image.tag -}}
{{- printf "%s/%s:%s" .Values.image.registry .Values.image.repository $tag -}}
{{- end -}}

{{- define "caddy-gateway.labels" -}}
app.kubernetes.io/name: {{ include "caddy-gateway.serviceAccountName" . }}
app.kubernetes.io/component: operator
app.kubernetes.io/instance: {{ include "caddy-gateway.namespace" . }}
app.kubernetes.io/part-of: {{ include "caddy-gateway.namespace" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end -}}

{{- define "caddy-gateway.selectorLabels" -}}
app.kubernetes.io/name: {{ include "caddy-gateway.serviceAccountName" . }}
app.kubernetes.io/component: operator
app.kubernetes.io/instance: {{ include "caddy-gateway.namespace" . }}
app.kubernetes.io/part-of: {{ include "caddy-gateway.namespace" . }}
{{- end -}}
