{{- define "artifact.forgeEnabled" -}}
{{- if dig "forge" "enabled" false (.Values.global | default dict) -}}true{{- end -}}
{{- end -}}

{{- define "artifact.lowerConfigKeys" -}}
{{- $result := dict -}}
{{- range $key, $value := . -}}
  {{- $_ := set $result (lower $key) $value -}}
{{- end -}}
{{- $result | toJson -}}
{{- end -}}

{{- define "artifact.probeProtocol" -}}
{{- if eq .Values.probes.mode "tcp" -}}
  TCP
{{- else if ne .Values.probes.mode "http" -}}
  {{- fail "probes.mode must be http or tcp" -}}
{{- else if include "artifact.forgeEnabled" . -}}
  HTTP
{{- else -}}
  {{- $config := include "artifact.lowerConfigKeys" .Values.config | fromJson -}}
  {{- $http := include "artifact.lowerConfigKeys" (get $config "httpserver" | default dict) | fromJson -}}
  {{- $tls := include "artifact.lowerConfigKeys" (get $http "tls" | default dict) | fromJson -}}
  {{- $enable := get $tls "enable" -}}
  {{- $tlsEnabled := not (empty $enable) -}}
  {{- if kindIs "string" $enable -}}
    {{- $tlsEnabled = has (lower $enable) (list "true" "t" "1") -}}
  {{- end -}}
  {{- $scheme := .Values.probes.scheme | default (ternary "HTTPS" "HTTP" $tlsEnabled) -}}
  {{- if not (has $scheme (list "HTTP" "HTTPS")) -}}
    {{- fail "probes.scheme must be HTTP or HTTPS" -}}
  {{- end -}}
  {{- if and (eq $scheme "HTTPS") (get $tls "clientcafile") -}}
    TCP
  {{- else -}}
    {{- $scheme -}}
  {{- end -}}
{{- end -}}
{{- end -}}

{{- define "artifact.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else if include "artifact.forgeEnabled" . -}}
{{- printf "%s-artifact" .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}{{ .Release.Name }}{{- end -}}
{{- end -}}

{{- define "artifact.secret" -}}
{{- if include "artifact.forgeEnabled" . -}}{{ printf "%s-artifact-env" .Release.Name }}
{{- else -}}{{ required "existingSecret is required" .Values.existingSecret }}{{- end -}}
{{- end -}}

{{- define "artifact.tlsSecret" -}}
{{- if include "artifact.forgeEnabled" . -}}{{ printf "%s-tls" .Release.Name }}
{{- else -}}{{ required "tlsSecret is required" .Values.tlsSecret }}{{- end -}}
{{- end -}}

{{- define "artifact.postgresSecret" -}}
{{- if include "artifact.forgeEnabled" . -}}{{ printf "%s-artifact-db" .Release.Name }}
{{- else -}}{{ required "postgres.existingSecret is required" .Values.postgres.existingSecret }}{{- end -}}
{{- end -}}

{{- define "artifact.postgresInitSecret" -}}
{{- if include "artifact.forgeEnabled" . -}}{{ printf "%s-artifact-db-init" .Release.Name }}
{{- else -}}{{ required "postgres.initSecret is required" .Values.postgres.initSecret }}{{- end -}}
{{- end -}}
