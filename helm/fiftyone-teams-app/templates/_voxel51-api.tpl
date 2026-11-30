{{/*
Name of the voxel51-api Deployment and Service.
*/}}
{{- define "voxel51-api.name" -}}
{{- .Values.voxel51ApiSettings.service.name | default "voxel51-api" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Selector labels for voxel51-api.
*/}}
{{- define "voxel51-api.selectorLabels" -}}
app.kubernetes.io/name: {{ include "voxel51-api.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Combined labels for voxel51-api.
*/}}
{{- define "voxel51-api.labels" -}}
{{ include "fiftyone-teams-app.commonLabels" . }}
{{ include "voxel51-api.selectorLabels" . }}
{{- end }}

{{/*
Environment variables for voxel51-api.

The database, its name, the auth secret and the encryption key come from the
same Secret `teams-api` reads: an API key minted in the app works against this
service, and it signs for storage with the cloud credentials saved in the app,
with nothing else to configure. `voxel51ApiSettings.env` carries the rest.
*/}}
{{- define "voxel51-api.env-vars-list" -}}
{{- $secretName := .Values.secret.name }}
{{- $s := .Values.voxel51ApiSettings }}
- name: V51_BIND
  value: {{ printf ":%.0f" (float64 $s.service.containerPort) | quote }}
- name: V51_METRICS_BIND
  value: {{ printf ":%.0f" (float64 $s.metrics.containerPort) | quote }}
- name: CAS_BASE_URL
  value: {{ printf "http://%s:%.0f/cas/api" .Values.casSettings.service.name (float64 .Values.casSettings.service.port) | quote }}
- name: FIFTYONE_AUTH_SECRET
  valueFrom:
    secretKeyRef:
      name: {{ $secretName }}
      key: fiftyoneAuthSecret
- name: FIFTYONE_DATABASE_NAME
  valueFrom:
    secretKeyRef:
      name: {{ $secretName }}
      key: fiftyoneDatabaseName
- name: FIFTYONE_DATABASE_URI
  valueFrom:
    secretKeyRef:
      name: {{ $secretName }}
      key: mongodbConnectionString
- name: FIFTYONE_ENCRYPTION_KEY
  valueFrom:
    secretKeyRef:
      name: {{ $secretName }}
      key: encryptionKey
{{- range $key, $val := $s.env }}
{{- if not (kindIs "invalid" $val) }}
- name: {{ $key }}
  value: {{ $val | quote }}
{{- end }}
{{- end }}
{{- range $key, $val := $s.secretEnv }}
- name: {{ $key }}
  valueFrom:
    secretKeyRef:
      name: {{ $val.secretName }}
      key: {{ $val.secretKey }}
{{- end }}
{{- end -}}
