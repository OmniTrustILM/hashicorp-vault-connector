{{/*
What is fixed for this connector and not a choice of the user. The README of chart-lib describes the settings:
https://github.com/OmniTrustILM/helm-common#settings
*/}}
{{- define "hashicorp-vault-connector.settings" -}}
{{- /* the default is the chart name, which is an alias with capital letters in the platform chart */}}
containerName: hashicorp-vault-connector
names:
  deployment: hashicorp-vault-connector-deployment
  service: hashicorp-vault-connector-service
  secret: hashicorp-vault-connector-secret
probePaths:
  liveness: /v1/health
  readiness: /v1/health
  startup: /v1/health
env:
  - name: SERVER_PORT
    value: {{ .Values.service.port | quote }}
  - name: LOG_LEVEL
    value: {{ .Values.logging.level | quote }}
{{- /* values.yaml has the keys of the older charts, so a key that is missing was set to null by the user */}}
legacyValues: true
proxy: true
database:
  env: fields
trustedCertificates:
  fixedNames: true
  mountPath: /etc/ssl/certs/ca.crt
{{- end -}}
