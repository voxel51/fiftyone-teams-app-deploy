{{/*
Name of the inference objects. The labeler's add "-labeler", hence 55.
*/}}
{{- define "inference.name" -}}
{{- .Release.Name | trunc 55 | trimSuffix "-" }}
{{- end }}

{{- define "inference.selectorLabels" -}}
app.kubernetes.io/name: fiftyone-inference
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "inference.labeler.selectorLabels" -}}
app.kubernetes.io/name: fiftyone-agentic-labeler
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "inference.chartLabels" -}}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
The Secret holding the shared token, under the key "token".
*/}}
{{- define "inference.tokenSecret" -}}
{{- .Values.sharedToken.secretName | default (printf "%s-token" (include "inference.name" .)) }}
{{- end }}

{{/*
Non empty when a backend is an LLM endpoint, which turns the labeler on.
*/}}
{{- define "inference.labeler.enabled" -}}
{{- range .Values.backends }}
{{- if eq (.kind | default "") "openai" }}true{{ end }}
{{- end }}
{{- end }}

{{/*
Pod settings both pods share. Values override the security defaults key by key.
*/}}
{{- define "inference.podSettings" -}}
securityContext:
  {{- toYaml (merge (deepCopy (.Values.podSecurityContext | default dict)) (dict "runAsNonRoot" true "runAsUser" 1000 "runAsGroup" 1000 "seccompProfile" (dict "type" "RuntimeDefault"))) | nindent 2 }}
{{- with .Values.nodeSelector }}
nodeSelector:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with .Values.affinity }}
affinity:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with .Values.tolerations }}
tolerations:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- end }}

{{- define "inference.securityContext" -}}
securityContext:
  {{- toYaml (merge (deepCopy (.Values.securityContext | default dict)) (dict "allowPrivilegeEscalation" false "capabilities" (dict "drop" (list "ALL")))) | nindent 2 }}
{{- end }}

{{/*
Fails unless the model the labeler calls is served on its route: the
inference service serves a generation model on the route of its wireFormat.
*/}}
{{- define "inference.labeler.checkModel" -}}
{{- if ne (.model.wireFormat | default "") .wireFormat }}
{{- fail (printf "model %s of backend %s needs wireFormat: %s, the route the labeler calls it on" .model.name .id .wireFormat) }}
{{- end }}
{{- $tasks := .model.tasks | default list }}
{{- if not (and (kindIs "slice" $tasks) (has "generation" $tasks)) }}
{{- fail (printf "model %s of backend %s needs generation in its tasks" .model.name .id) }}
{{- end }}
{{- end }}

{{/*
BACKENDS: the shipped model server backend, unless off, then yours.
*/}}
{{- define "inference.backends" -}}
{{- $backends := list }}
{{- if .Values.modelServer.enabled }}
{{- $urls := .Values.modelServer.urls | default list }}
{{- $sources := 0 }}
{{- if $urls }}{{ $sources = add1 $sources }}{{ end }}
{{- if .Values.modelServer.endpointsSecret }}{{ $sources = add1 $sources }}{{ end }}
{{- if .Values.modelServer.dns }}{{ $sources = add1 $sources }}{{ end }}
{{- if gt $sources 1 }}
{{- fail "modelServer: set one of urls, endpointsSecret or dns" }}
{{- end }}
{{- if or .Values.modelServer.endpointsSecret .Values.modelServer.dns }}
{{- /* None here: the endpoint file or DNS lists them, and can drop any */}}
{{- else }}
{{- if not $urls }}
{{- /* The fiftyone-model-server chart's Service per pod */}}
{{- range $i := until (int .Values.modelServer.replicas) }}
{{- $urls = append $urls (printf "http://%s-%d:8080" $.Values.modelServer.name $i) }}
{{- end }}
{{- end }}
{{- if not $urls }}
{{- fail "modelServer: no model server URL. Set modelServer.replicas to at least 1, or modelServer.urls" }}
{{- end }}
{{- end }}
{{- $endpoints := list }}
{{- range $urls }}
{{- $endpoints = append $endpoints (dict "url" .) }}
{{- end }}
{{- /* The service keeps the last of two backends with one id, so a second
model-server would take over the shipped backend */}}
{{- range .Values.backends }}
{{- if and (kindIs "map" .) (eq (.id | default "") "model-server") }}
{{- fail "backends: the id model-server is the shipped model server backend's: name yours otherwise, or set modelServer.enabled to false" }}
{{- end }}
{{- end }}
{{- /* No models: the service reads them from the model servers */}}
{{- $shipped := dict "id" "model-server" "kind" "model-server" "auth" (dict "mode" "none") }}
{{- if .Values.modelServer.tokenSecret }}
{{- /* The model servers' token, from MODEL_SERVER_TOKEN */}}
{{- $_ := set $shipped "auth" (dict "mode" "bearer-token" "tokenEnv" "MODEL_SERVER_TOKEN") }}
{{- end }}
{{- $backends = append $backends (set $shipped "endpoints" $endpoints) }}
{{- end }}
{{- /* When two backends have the same id, the service keeps only the last one
and drops the models of the first. The labeler may call one of those models. */}}
{{- $ids := dict }}
{{- range .Values.backends }}
{{- if and (kindIs "map" .) .id }}
{{- if hasKey $ids (toString .id) }}
{{- fail (printf "backends: two backends have the id %v. Give each backend its own id." .id) }}
{{- end }}
{{- $_ := set $ids (toString .id) true }}
{{- end }}
{{- end }}
{{- $backends = concat $backends (.Values.backends | default list) }}
{{- if $backends }}
{{- toYaml $backends }}
{{- else }}
{{- "[]" }}
{{- end }}
{{- end }}

{{/*
LICENSE_KEY_FILE_PATHS: one file per license Secret, as mounted.
*/}}
{{- define "inference.licensePaths" -}}
{{- $paths := list }}
{{- range .Values.licenseSecrets }}
{{- $paths = append $paths (printf "/opt/fiftyone/licenses/%s" .) }}
{{- end }}
{{- join "," $paths }}
{{- end }}

{{/*
The labeler's env, as JSON, from the first LLM backend: OpenAI with files
when one is declared, else Chat Completions on that backend's first model.
Fails on a backend the labeler cannot use, naming it.
*/}}
{{- define "inference.labeler.env" -}}
{{- $llm := dict }}
{{- $files := dict }}
{{- range .Values.backends }}
{{- if eq (.kind | default "") "openai" }}
{{- if not $llm }}
{{- $llm = . }}
{{- end }}
{{- if and .openaiHosted .files (not $files) }}
{{- $files = . }}
{{- end }}
{{- end }}
{{- end }}
{{- $env := dict
  "LABELER_SERVICE_MODE" "shared"
  "LABELER_AUTH_MODE" "shared-token"
  "FIFTYONE_INFERENCE_URL" (printf "http://%s:8080" (include "inference.name" .))
}}
{{- if $files }}
{{- /* OpenAI with files: gpt-6-sol on the Responses API, examples as uploaded files */}}
{{- $id := $files.id | default "of kind openai" }}
{{- $models := $files.models | default list }}
{{- if not (kindIs "slice" $models) }}
{{- fail (printf "backend %s: models must be a list" $id) }}
{{- end }}
{{- $sol := dict }}
{{- range $models }}
{{- if and (kindIs "map" .) (eq (.name | default "") "gpt-6-sol-responses") }}
{{- $sol = . }}
{{- end }}
{{- end }}
{{- if not $sol }}
{{- fail (printf "backend %s is OpenAI with files, so the labeler calls its model gpt-6-sol-responses: declare it (see the README)" $id) }}
{{- end }}
{{- include "inference.labeler.checkModel" (dict "model" $sol "id" $id "wireFormat" "openai-responses") }}
{{- $_ := set $env "LABELER_CONFIG_FILE" "/app/configs/remote-gpt-6-sol.json" }}
{{- else }}
{{- /* Any other OpenAI compatible LLM: Chat Completions with inline images,
through this chart's service, on the first model of the first LLM backend.
No key of its own, so the engine sends FIFTYONE_INFERENCE_TOKEN. The shared
service needs a pixel limit, and a json schema constraint works on every
host, a regex only on vLLM. */}}
{{- $id := $llm.id | default "of kind openai" }}
{{- $models := $llm.models | default list }}
{{- if not (kindIs "slice" $models) }}
{{- fail (printf "backend %s: models must be a list" $id) }}
{{- end }}
{{- if not $models }}
{{- fail (printf "backend %s declares no models: the labeler calls its first one" $id) }}
{{- end }}
{{- $model := first $models }}
{{- if not (and (kindIs "map" $model) $model.name) }}
{{- fail (printf "backend %s: each model must be an object with a name, such as `- name: my-model`, not a plain string" $id) }}
{{- end }}
{{- include "inference.labeler.checkModel" (dict "model" $model "id" $id "wireFormat" "openai-chat") }}
{{- /* The labeler sizes how many examples a test may carry from the image
count alone, which bounds the request, images being inline. Not from the
context window: its image token estimate is Gemma's */}}
{{- $images := ($model.limits | default dict).maxImagesPerRequest }}
{{- if not $images }}
{{- fail (printf "model %s of backend %s declares no limits.maxImagesPerRequest: the labeler needs it to bound how many images a request carries" $model.name $id) }}
{{- end }}
{{- $engine := dict
  "base_url_env" "LABELER_INFERENCE_BASE_URL"
  "api_key_env" nil
  "model" $model.name
  "max_pixels" 1048576
  "structured_output" "auto"
  "max_images" ($images | int64)
}}
{{- $_ := set $env "LABELER_CONFIG_FILE" "/app/configs/remote-vllm-openai.json" }}
{{- $_ := set $env "LABELER_ENGINE_CONFIG" ($engine | toJson) }}
{{- end }}
{{- toJson $env }}
{{- end }}
