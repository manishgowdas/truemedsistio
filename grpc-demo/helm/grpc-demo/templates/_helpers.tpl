{{/*
Full ECR registry host, e.g. 123456789012.dkr.ecr.us-east-1.amazonaws.com
Uses .Values.ecr.registry verbatim if set, otherwise derives it from
accountId + region.
*/}}
{{- define "grpc-demo.ecrRegistry" -}}
{{- if .Values.ecr.registry -}}
{{ .Values.ecr.registry }}
{{- else -}}
{{ .Values.ecr.accountId }}.dkr.ecr.{{ .Values.ecr.region }}.amazonaws.com
{{- end -}}
{{- end -}}

{{/* Full image ref for the server, e.g. <registry>/grpc-demo-server:latest */}}
{{- define "grpc-demo.serverImage" -}}
{{ include "grpc-demo.ecrRegistry" . }}/{{ .Values.server.image.repository }}:{{ .Values.server.image.tag }}
{{- end -}}

{{/* Full image ref for the client */}}
{{- define "grpc-demo.clientImage" -}}
{{ include "grpc-demo.ecrRegistry" . }}/{{ .Values.client.image.repository }}:{{ .Values.client.image.tag }}
{{- end -}}
