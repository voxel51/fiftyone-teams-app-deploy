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
Fail the render on settings that cannot work together.

The pod must outlive its own shutdown: the delay before it stops accepting
requests, then the time the requests in flight get to finish. A grace period
shorter than that has the kubelet kill the container mid-request.
*/}}
{{- define "voxel51-api.validate" -}}
{{- $s := .Values.voxel51ApiSettings }}
{{- if lt (float64 $s.terminationGracePeriodSeconds) (add (float64 $s.shutdown.delaySeconds) (float64 $s.shutdown.timeoutSeconds) | float64) }}
{{- fail "voxel51ApiSettings.terminationGracePeriodSeconds must be at least voxel51ApiSettings.shutdown.delaySeconds plus voxel51ApiSettings.shutdown.timeoutSeconds." }}
{{- end }}
{{- if and $s.postgres.secretName (not $s.postgres.secretKey) }}
{{- fail "voxel51ApiSettings.postgres.secretName is set without voxel51ApiSettings.postgres.secretKey." }}
{{- end }}
{{- if and $s.redis.secretName (not $s.redis.secretKey) }}
{{- fail "voxel51ApiSettings.redis.secretName is set without voxel51ApiSettings.redis.secretKey." }}
{{- end }}
{{- end }}

{{/*
Environment variables for voxel51-api.

The database, its name, the auth secret and the encryption key come from the
same Secret `teams-api` reads: an API key minted in the app works against this
service, and it signs for storage with the cloud credentials saved in the app,
with nothing else to configure. The addresses of the app, of `teams-api` and of
the queue of Activity come from the values of those services.
`voxel51ApiSettings.env` and `voxel51ApiSettings.secretEnv` carry the rest, and
a variable named there replaces the one the chart would set.
*/}}
{{- define "voxel51-api.env-vars-list" -}}
{{- $secretName := .Values.secret.name }}
{{- $s := .Values.voxel51ApiSettings }}
{{- $set := merge (dict) ($s.env | default dict) ($s.secretEnv | default dict) }}
- name: V51_BIND
  value: {{ printf ":%.0f" (float64 $s.service.containerPort) | quote }}
- name: V51_METRICS_BIND
  value: {{ printf ":%.0f" (float64 $s.metrics.containerPort) | quote }}
- name: V51_SHUTDOWN_DELAY_SECONDS
  value: {{ printf "%.0f" (float64 $s.shutdown.delaySeconds) | quote }}
- name: V51_SHUTDOWN_TIMEOUT_SECONDS
  value: {{ printf "%.0f" (float64 $s.shutdown.timeoutSeconds) | quote }}
- name: CAS_BASE_URL
  value: {{ printf "http://%s:%.0f/cas/api" .Values.casSettings.service.name (float64 .Values.casSettings.service.port) | quote }}
{{- if not (hasKey $set "V51_MANAGEMENT_GRAPHQL_URL") }}
- name: V51_MANAGEMENT_GRAPHQL_URL
  value: {{ printf "http://%s:%.0f/graphql/v1" (include "teams-api.name" .) (float64 .Values.apiSettings.service.port) | quote }}
{{- end }}
{{- if and .Values.teamsAppSettings.dnsName (not (hasKey $set "V51_APP_URL")) }}
- name: V51_APP_URL
  value: {{ printf "https://%s" .Values.teamsAppSettings.dnsName | quote }}
{{- end }}
{{- if and .Values.activitySettings.enabled .Values.fiftyoneMq.enabled (not (hasKey $set "V51_ACTIVITY_REDIS_URL")) }}
- name: V51_ACTIVITY_REDIS_URL
  value: {{ include "fiftyone-mq.redis.url" . | quote }}
{{- end }}
{{- range $key := list "FIFTYONE_DEFAULT_DATASET_PERMISSION" "FIFTYONE_DISABLED_OPERATORS" }}
{{- $val := get ($.Values.apiSettings.env | default dict) $key }}
{{- if and (not (kindIs "invalid" $val)) (ne (toString $val) "") (not (hasKey $set $key)) }}
- name: {{ $key }}
  value: {{ $val | quote }}
{{- end }}
{{- end }}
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
{{- if and $s.postgres.secretName (not (hasKey $set "V51_POSTGRES_URI")) }}
- name: V51_POSTGRES_URI
  valueFrom:
    secretKeyRef:
      name: {{ $s.postgres.secretName }}
      key: {{ $s.postgres.secretKey }}
{{- if not (hasKey $set "V51_POSTGRES_MAX_CONNS") }}
- name: V51_POSTGRES_MAX_CONNS
  value: {{ printf "%.0f" (float64 $s.postgres.maxConns) | quote }}
{{- end }}
{{- end }}
{{- if and $s.redis.secretName (not (hasKey $set "V51_REDIS_URL")) }}
- name: V51_REDIS_URL
  valueFrom:
    secretKeyRef:
      name: {{ $s.redis.secretName }}
      key: {{ $s.redis.secretKey }}
{{- end }}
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
