[English](README.md) | [简体中文](README_ZH.md)

![KubeTask](kubetask.png)

# KubeTask

Smart cloud-native task scheduling platform — a lightweight distributed task scheduling system built on the Kubernetes Operator pattern.

KubeTask describes tasks and workflows with custom resources (CRDs): a `Task` is turned into a Kubernetes Job by the controller, while a `Workflow` orchestrates multiple Tasks as a flat DAG. A Vue 3 web console and the in-process Gin REST API ship in the same process and are served on the same port. Compared with native CronJob, it provides a unified task view, task state machine, execution history, real-time logs, statistics/trends, and a visual operations UI.

> Positioning: lightweight, extensible, and easy to deploy — suitable for small/medium teams, edge computing (k3s), and cloud-native learning.

Working-tree status (2026-11-07): Workflow orchestration/UI, Helm auth configuration, RBAC, optional namespace tenant isolation, CI/CD API keys, Events auditing, global webhooks, and SMTP email alerts are implemented. Full P2.2/P2.3 deployment acceptance is pending. Resource-aware scheduling has moved to v0.3.0. See [project status](docs/PROJECT_STATUS.md) for verification details.

## Features

- **Task CRD (Cluster-scoped)**: `kubetask.kubetask.io/v1`, supports three task types
  - `Cron`: standard 5-field cron expressions (`robfig/cron`)
  - `OneTime`: executes immediately after creation
  - `Delay`: executes after a configurable delay
- **Controller orchestration**: watches Tasks → creates/cleans up Kubernetes Jobs, and syncs Job status back to Task status
  - State machine: `Pending → Running → Succeeded / Failed / Suspended`
  - Keeps the latest 10 execution records plus cumulative success/failure counters
  - Finalizer + OwnerReference: deleting a Task automatically cleans up its Jobs
  - Kubernetes Job Controller handles retries (`backoffLimit`, default 3); Task counters reflect terminal Job outcomes
  - Timeout control (`activeDeadlineSeconds`) and automatic Job cleanup (`ttlSecondsAfterFinished`)
  - Cron concurrency policies: `Allow` / `Forbid` / `Replace`
  - Manual trigger, suspend, and resume
- **Workflow CRD (DAG orchestration, cluster-scoped, short name `wf`)**: flat DAGs for multi-task dependencies
  - `spec.tasks[]` declares nodes and their `dependsOn` edges directly, with no entrypoint / templates indirection
  - Each node provides exactly one execution spec: a `template` referencing `spec.taskTemplates`, or an inline `taskSpec` (reusing `TaskSpec`, enforced by CEL)
  - `maxParallel` caps concurrently running nodes; `runOnFailure` marks failure-branch nodes
  - Phases: Workflow `Pending → Running → Succeeded / Failed`, node `Pending / Running / Succeeded / Failed / Skipped`
  - One Workflow CR represents one run; child Tasks are named `<workflow>-<node>` for deterministic, idempotent creation
- **DAG validation and topology library (`internal/workflow`)**: pure logic package with no Kubernetes client dependency, so the controller only orchestrates
  - Kahn topological sort, dependency cycle detection, and parallel level computation (`Levels()`)
  - Nine stable validation reasons (no tasks, duplicate name, self dependency, unknown dependency, duplicate dependency, missing template, and more) for API `reason` and controller `status.message`
  - Unit tests cover validation, topological order, levels, and child Task naming
- **REST API**: task CRUD, trigger, suspend/resume, stats, trends, and SSE streaming logs
- **Web UI (bundled with the image)**: Vue 3 + Vite + native SVG charts with dashboard, task management, live logs, and workflow list/detail pages; Dagre lays out DAGs with status colors, zoom, node inspection, and child Task/log links; the Dockerfile builds the frontend automatically, so no separate deployment is needed
- **SSE streaming logs**: reads Job Pod logs in real time through the Kubernetes API with `tail`, `sinceSeconds`, and `follow` support
- **Configuration**: environment variables > YAML > defaults (Viper, `KUBETASK_` prefix); explicit authentication flags override environment variables
- **Global notifications**: Task execution failures and timeouts can trigger webhooks or SMTP email alerts with Workflow child context. Each channel has an independent queue, deduplication and bounded retries for best-effort delivery.
- **Optional authentication and authorization**: ServiceAccount TokenReview and SubjectAccessReview RBAC; in-memory UI Token settings support HTTP and fetch SSE, with caller permissions checked before business operations
- **Structured logging**: Zap with console / JSON formats
- **Observability**: controller-runtime metrics, `/healthz` health check, `/readyz` readiness check
- **Standalone mode**: when Kubernetes configuration cannot be loaded and authentication is disabled, `/healthz` returns 200 and other requests return a 503 hint
- **One-click deployment**: multi-stage Dockerfile, Helm chart, and a k3s install script

## Architecture

```mermaid
flowchart LR
    subgraph User Layer
        UI[Web UI<br/>Vue 3 + SVG]
        API[REST API<br/>Gin]
        CLI[kubectl / CR]
    end

    subgraph Control Plane
        CRD[Task / Workflow CRD<br/>kubetask.kubetask.io/v1]
        CTRL[Task Reconciler<br/>controller-runtime]
        WCTRL[Workflow Reconciler<br/>controller-runtime]
        DAGPKG[internal/workflow<br/>validation / order / levels]
    end

    subgraph Execution Layer
        JOB[Kubernetes Job<br/>namespace: default]
        POD[Job Pod]
    end

    UI --> API
    API --> CRD
    CLI --> CRD
    CRD --> CTRL
    CTRL --> JOB
    JOB --> POD
    POD -- status sync --> CTRL
    CRD --> WCTRL
    WCTRL --> DAGPKG
    WCTRL -- creates child Tasks --> CRD
```

The controller and HTTP server run in the same process: `cmd/main.go` starts the controller-runtime Manager and launches the Gin server in a goroutine. Workflows are scheduled by `WorkflowReconciler`: it validates the DAG with `internal/workflow`, creates child Tasks according to dependencies and `maxParallel`, mirrors child Task state back into `status.nodes`, and handles failure branches through `runOnFailure` nodes.

## Quick Start

### Prerequisites

- Go 1.27.3 (see `go.mod`)
- Node.js 22.12+ and npm (for local frontend builds; the Dockerfile uses Node 22)
- Docker (for image builds)
- kubectl and a Kubernetes cluster (k3s recommended; tests run against envtest K8s v1.35.0)
- Helm 3 (optional, for chart deployment)

### Run Locally

Make sure `~/.kube/config` points to your target cluster, then run:

```bash
kubectl apply -f config/crd/bases/
go run ./cmd/main.go
```

Or build and run:

```bash
go build -o bin/manager ./cmd/
./bin/manager
```

Default listeners:

| Port | Purpose |
|------|---------|
| `:8080` | Web UI + REST API (Gin, same port) |
| `:8081` | Health `/healthz`, readiness `/readyz` |
| `:8443` | Prometheus metrics (TLS secure mode by default) |

> If Kubernetes configuration cannot be loaded and authentication is disabled, standalone mode starts without the Web UI or the 8081/8443 listeners. Loading a configuration for an unreachable cluster does not guarantee this fallback.
> The Web UI directory is configured with `web-dir` (default `/web/dist`, bundled inside the image). Run `npm ci` and `npm run build` in `web/`, return to the repository root, then set `KUBETASK_WEB_DIR=web/dist` before starting the backend. In PowerShell use `$env:KUBETASK_WEB_DIR = 'web/dist'`.

### One-Command k3s Deployment

```bash
bash deploy/k3s/install.sh
```

The script installs k3s, builds and imports the image, runs `helm upgrade --install`, and waits for the Pod to become ready.

### Helm Deployment

```bash
# 1. Build the image
docker build -t kubetask/controller:v0.2.0 .

# 2. Install
helm install kubetask ./charts/kubetask \
  --set image.repository=kubetask/controller \
  --set image.tag=v0.2.0 \
  --set image.pullPolicy=Never

# 3. Access the Web UI and API (same port)
kubectl port-forward svc/kubetask 8080:8080
# Open http://localhost:8080 in your browser
```
### Verify the Deployment

```bash
curl -s http://localhost:8080/healthz          # {"status":"ok"}
curl -s http://localhost:8080/api/v1/stats     # JSON stats
curl -s http://localhost:8080/ | head          # SPA index.html
```


### Create Your First Task

```bash
kubectl apply -f - <<'EOF'
apiVersion: kubetask.kubetask.io/v1
kind: Task
metadata:
  name: hello-kubetask
spec:
  type: OneTime
  image: busybox
  command: ["echo", "Hello from KubeTask!"]
EOF
```

Inspect task status and execution history:

```bash
kubectl get task hello-kubetask -o yaml
```

### Run the Web UI in Development Mode

The frontend source lives in `web/`. Production deployment does not need a separate frontend (the image build produces the static assets automatically); start Vite only when you want to work on the UI:

```bash
cd web
npm ci
npm run dev
```

The Vite dev server runs at `http://localhost:5173` and proxies `/api` to `http://localhost:8080`.
## REST API

Full request parameters, response shapes, error codes, and SSE log details live in the [API reference](docs/API.md).

> The Workflow HTTP API is available (create / list / get / delete). The detail endpoint returns the nodes, edges, topological order, and parallel levels the frontend DAG view needs.

Open Workflows in the top navigation, filter by phase, and select a name to view its DAG. The graph supports zoom, fit-to-window, and node inspection; dashed edges indicate failure branches. Child Task and log links are available for scheduled nodes. Active workflow details refresh every five seconds by default and stop polling at a terminal phase; automatic refresh can be disabled and manual refresh remains available. The UI can create workflows; use the API or `kubectl` to delete them.

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/healthz` | Health check |
| `POST` | `/api/v1/tasks` | Create a task |
| `GET` | `/api/v1/tasks?page=1&pageSize=20&type=Cron&phase=Running` | List tasks (pagination + type/phase filters) |
| `GET` | `/api/v1/tasks/:name` | Get a task |
| `PUT` | `/api/v1/tasks/:name` | Update a task |
| `DELETE` | `/api/v1/tasks/:name` | Delete a task |
| `POST` | `/api/v1/tasks/:name/trigger` | Manually trigger execution |
| `POST` | `/api/v1/tasks/:name/suspend` | Suspend a task |
| `POST` | `/api/v1/tasks/:name/resume` | Resume a task |
| `GET` | `/api/v1/tasks/:name/logs?tail=100&follow=true&sinceSeconds=60` | SSE streaming logs |
| `GET` | `/api/v1/stats` | Task stats (status + type distribution) |
| `GET` | `/api/v1/stats/trend` | Daily execution trend |
| `POST` | `/api/v1/workflows` | Create a workflow (DAG orchestration) |
| `GET` | `/api/v1/workflows?page=1&pageSize=20&phase=Running` | List workflows (pagination + phase filter) |
| `GET` | `/api/v1/workflows/:name` | Get a workflow with DAG graph data |
| `DELETE` | `/api/v1/workflows/:name` | Delete a workflow (child Tasks cleaned up asynchronously) |

Examples:

```bash
# Create a Cron task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{
    "metadata": {"name": "backup-db"},
    "spec": {
      "type": "Cron",
      "schedule": "0 2 * * *",
      "image": "postgres:15",
      "command": ["pg_dump", "mydb"]
    }
  }'

# Get stats
curl http://localhost:8080/api/v1/stats

# Stream logs
curl -N 'http://localhost:8080/api/v1/tasks/hello-kubetask/logs?tail=100&follow=true'
```

## Task CRD Examples

### OneTime

```yaml
apiVersion: kubetask.kubetask.io/v1
kind: Task
metadata:
  name: data-import
spec:
  type: OneTime
  image: alpine
  command: ["sh", "-c", "wget -qO- http://example.com/data | psql -U app"]
  backoffLimit: 3
  activeDeadlineSeconds: 3600
  ttlSecondsAfterFinished: 300
```

### Cron

```yaml
apiVersion: kubetask.kubetask.io/v1
kind: Task
metadata:
  name: nightly-backup
spec:
  type: Cron
  schedule: "0 2 * * *"          # every day at 02:00 (standard 5 fields)
  image: postgres:15
  command: ["pg_dump", "-f", "/backup/db.sql"]
  concurrencyPolicy: Forbid      # Allow / Forbid / Replace
  env:
    - name: PGPASSWORD
      value: secret
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 500m
      memory: 512Mi
```

### Delay

```yaml
apiVersion: kubetask.kubetask.io/v1
kind: Task
metadata:
  name: warmup-cache
spec:
  type: Delay
  delay: 30s                    # format: "30s", "5m", "1h"
  image: busybox
  command: ["sh", "-c", "curl -s https://api.example.com/cache/warmup"]
```

## Workflow CRD Example (DAG)

One Workflow CR is one DAG run: a node runs after every `dependsOn` dependency succeeds, while a `runOnFailure: true` node waits for all dependencies to reach a terminal phase and runs when at least one of them is `Failed / Skipped` (if all succeed, the node is marked `Skipped`). In the sample below `build → test` runs in sequence and `notify-failure` is the failure branch.

```yaml
apiVersion: kubetask.kubetask.io/v1
kind: Workflow
metadata:
  name: workflow-sample
spec:
  maxParallel: 2                # concurrent node limit, 0 means unlimited
  tasks:
    - name: build
      template: go-build
    - name: test
      dependsOn: [build]
      template: go-test
    - name: notify-failure
      dependsOn: [test]
      runOnFailure: true        # runs only when dependencies fail
      template: notify
  taskTemplates:                # named templates, reusable by multiple nodes
    go-build:
      type: OneTime             # Workflow nodes must be OneTime
      image: golang:1.27.3
      command: ["go", "build", "./..."]
      backoffLimit: 3
    go-test:
      type: OneTime
      image: golang:1.27.3
      command: ["go", "test", "./..."]
    notify:
      type: OneTime
      image: curlimages/curl
      command: ["sh", "-c", "echo workflow failed"]
```

Nodes can also inline their execution spec instead of referencing a template:

```yaml
    - name: inline-node
      taskSpec:
        type: OneTime
        image: busybox
        command: ["echo", "inline task"]
```

Other constraints: a node must set exactly one of `template` or `taskSpec`; node names must match `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`; at most 50 nodes; dependency cycles are rejected by `internal/workflow` at runtime.

## Configuration

Configuration is loaded from YAML and environment variables (`KUBETASK_` prefix), with environment variables taking precedence.
The new authentication settings also support CLI flags: explicit flags > environment variables > YAML > defaults.
The existing `metrics-bind-address`, `leader-elect`, and `health-probe-bind-address` flags remain registered without being bound to the configuration loader.

The config file is looked up as `kubetask.yaml` in the current directory or `./config`, and can be overridden with `--config <path>`:

```yaml
# kubetask.yaml
api-port: 8080
api-host: "0.0.0.0"
log-level: info          # debug / info / warn / error
log-format: console      # console / json
metrics-bind-address: ":8443"
metrics-secure: true
health-probe-bind-address: ":8081"
leader-elect: true
enable-http2: false
web-dir: /web/dist      # Web UI static directory (default inside the image)
auth-enabled: false    # Enable Bearer authentication, RBAC, and write auditing
auth-audience: ""      # Required when authentication is enabled, e.g. kubetask
tenant-isolation-enabled: false # Scope API access and Jobs by caller namespace
auth-api-keys-file: ""          # Optional JSON file of API key digest bindings
webhook-enabled: false
webhook-url: ""        # Required when enabled; can be injected from a Secret through the environment
webhook-timeout: 5s
webhook-max-retries: 3  # Retries after the first attempt
```

| Key | Env var | Default | Description |
|-----|---------|---------|-------------|
| `api-host` | `KUBETASK_API_HOST` | `0.0.0.0` | HTTP listen address |
| `api-port` | `KUBETASK_API_PORT` | `8080` | HTTP port |
| `web-dir` | `KUBETASK_WEB_DIR` | `/web/dist` | Web UI static directory; when missing, only the UI is disabled and the API keeps running |
| `auth-enabled` | `KUBETASK_AUTH_ENABLED` | `false` | Enable Bearer authentication, RBAC, and authenticated write auditing; also supports `--auth-enabled` |
| `auth-audience` | `KUBETASK_AUTH_AUDIENCE` | Empty string | Expected token audience, required when enabled; also supports `--auth-audience` |
| `tenant-isolation-enabled` | `KUBETASK_TENANT_ISOLATION_ENABLED` | `false` | Scope API resources and Jobs to the authenticated identity's namespace; requires auth |
| `auth-api-keys-file` | `KUBETASK_AUTH_API_KEYS_FILE` | Empty string | JSON file of CI key digests and account bindings; requires auth |
| `webhook-enabled` | `KUBETASK_WEBHOOK_ENABLED` | `false` | Enable global Task failure/timeout notifications |
| `webhook-url` | `KUBETASK_WEBHOOK_URL` | Empty string | HTTP(S) receiver URL without userinfo or fragment |
| `webhook-timeout` | `KUBETASK_WEBHOOK_TIMEOUT` | `5s` | Total timeout per request, from 1 to 30 seconds |
| `webhook-max-retries` | `KUBETASK_WEBHOOK_MAX_RETRIES` | `3` | Additional retries, from 0 to 5; at most four attempts by default |
| `log-level` | `KUBETASK_LOG_LEVEL` | `info` | Log level |
| `log-format` | `KUBETASK_LOG_FORMAT` | `console` | Log format |
| `metrics-bind-address` | `KUBETASK_METRICS_BIND_ADDRESS` | `:8443` | Metrics address |
| `metrics-secure` | `KUBETASK_METRICS_SECURE` | `true` | Enable TLS for metrics |
| `health-probe-bind-address` | `KUBETASK_HEALTH_PROBE_BIND_ADDRESS` | `:8081` | Probe address |
| `leader-elect` | `KUBETASK_LEADER_ELECT` | `true` | Enable leader election |
| `enable-http2` | `KUBETASK_ENABLE_HTTP2` | `false` | Enable HTTP/2 |

> The `database-*` keys are reserved (planned PostgreSQL persistence) and are not used by the current version.

Authentication applies to all `/api/v1` endpoints; health checks and static assets stay public.
With authentication enabled, both identity and RBAC checks are required. Failure to load Kubernetes configuration stops startup. Review permissions are not probed at startup; review failures return 503 at request time. A valid Token without the required resource permissions receives 403.
Use **API 认证** in the top navigation to enter a ServiceAccount token. API requests and SSE logs
send it in the Authorization header. Tokens stay in page memory and must be entered again after a reload.
Replacing or clearing a token cancels old requests and reloads the current view. A 401 prompts for a new token;
403/503 responses keep the credential. See the
[API documentation](docs/API.md#11-认证配置与路由接入) for configuration, responses, and authorization boundaries.

Helm uses `auth.enabled` and `auth.audience` to enable access control; `auth.tenantIsolation` enables tenant scoping separately. CI uses a `ktk_` Bearer key; the server mounts digest bindings through `auth.apiKeys.existingSecret`. Task and Workflow names stay globally unique, and existing objects are not migrated automatically.

The global webhook emits `task.failed` for a terminal Job failure and `task.timeout` for `DeadlineExceeded`. Pod retries, success, deletion, and validation failures without a Job produce no notification. Initial synchronization skips historical failures; restarting does not backfill them. Queue overflow, shutdown, or exhausted retries may lose events; receivers should deduplicate by `eventId`. Workflow summaries, robot-specific formats, signatures and custom authentication headers are outside this MVP. See the [P2.3 design](PROJECT_PLAN.md#全局通用-webhook-mvp2026-10-26-定案) for the protocol and delivery limits.

Helm reads the receiver URL from an existing Secret in the release namespace:

```bash
kubectl -n default create secret generic kubetask-webhook \
  --from-literal=url='https://example.com/hooks/kubetask'
helm upgrade --install kubetask ./charts/kubetask --namespace default \
  --set webhook.enabled=true \
  --set webhook.existingSecret.name=kubetask-webhook
```

The default Secret key is `url`; override it with `webhook.existingSecret.key`. The chart does not create the Secret. Restart Pods after configuration changes and use a newly built image containing this implementation; the chart's default image tag is `v0.2.0`.

To relay alerts to a WeCom group robot, provide its webhook URL in the `WECOM_WEBHOOK_URL` environment variable and run `python deploy/wecom_relay.py`. On the same host, set KubeTask's `webhook-url` to `http://127.0.0.1:8090/hooks/kubetask`. For a cluster deployment, bind the [relay](deploy/wecom_relay.py) to a trusted internal interface with `--host` and configure a URL reachable from the KubeTask Pod.

The relay uses the Python 3 standard library. It acknowledges delivery when WeCom returns `errcode: 0`, delegates retries for rate limits and temporary transport failures to KubeTask, and returns `422` when WeCom rejects a message.

### Email alerts

SMTP and webhook delivery have independent switches, queues, deduplication and retries. Email uses the same terminal Job failure and timeout events. Default messages include Task, Namespace, Job, reason, event ID and optional Workflow context.

Enable `smtp-enabled`, configure `smtp-address` as `host:port`, and provide `smtp-from` and `smtp-to`. The YAML recipient list is an array; `KUBETASK_SMTP_TO` accepts comma-separated addresses. Sender and recipients are bare ASCII email addresses. `smtp-tls` defaults to `starttls` (commonly port 587); `implicit` supports direct TLS connections (commonly port 465). Both verify the server certificate. Set `smtp-username` and `smtp-password` together for AUTH PLAIN, or leave both empty for an SMTP relay. All keys accept the corresponding `KUBETASK_SMTP_*` environment variable.

```yaml
smtp:
  enabled: true
  address: smtp.example.com:587
  tls: starttls
  from: alerts@example.com
  to:
    - ops@example.com
  existingSecret:
    name: kubetask-smtp
```

The existing Secret contains `username` and `password`. `smtp.timeout` defaults to `10s` (1–60 seconds); `smtp.maxRetries` defaults to `3` (0–5 additional attempts). YAML uses `smtp-timeout` and `smtp-max-retries`. SMTP 4xx responses and connection failures before completing DATA can be retried; 5xx rejections stop delivery. The body is submitted after all recipients are accepted. A missing acknowledgement after DATA stops resending and logs `smtp_ack_unknown`. Retries keep a stable Message-ID. Success means the SMTP server accepted the message for delivery.

Optional `smtp-subject-template` and `smtp-body-template` use Go `text/template` with the webhook Event fields, such as `.Type`, `.Task.Name`, `.Execution.Namespace`, `.Execution.JobName`, `.Execution.Reason` and `.ID`. Guard optional Workflow context with `{{if .Workflow}}...{{end}}`. Invalid syntax fails startup; execution errors and multiline subjects stop that email. Helm uses `smtp.subjectTemplate` and `smtp.bodyTemplate`. Restart Pods after changes. Delivery retains the webhook's best-effort queue and restart boundaries.

## Project Structure

```
kubetask/
├── cmd/main.go                     # Entry point (Controller + Gin HTTP in one process)
├── api/v1/                         # Task / Workflow CRD types
│   ├── task_types.go
│   ├── workflow_types.go           # Flat DAG spec and CEL validation rules
│   ├── groupversion_info.go
│   └── zz_generated.deepcopy.go    # auto-generated, do not edit
├── internal/
│   ├── config/                     # Viper: env > YAML > defaults; explicit auth flags override env
│   ├── logger/                     # Zap structured logging
│   ├── auth/                       # TokenReview, API keys, and SubjectAccessReview
│   ├── tenant/                     # Tenant labels, request scope, and Job lookup
│   ├── notification/               # Job failure observation and webhook / SMTP delivery
│   ├── naming/                     # Shared Task name length limit
│   ├── controller/                 # Task / Workflow Reconciler + envtest suites
│   ├── workflow/                   # DAG validation / topological order / levels (pure logic + unit tests)
│   ├── api/                        # Gin router + handlers (CRUD / logs / stats) and Web UI static serving
│   └── testutil/                   # envtest process cleanup on Windows
├── docs/API.md                     # HTTP API reference
├── web/                            # Vue 3 + Vite + native SVG charts frontend
├── charts/kubetask/                # Helm chart
├── deploy/k3s/                     # k3s one-click install script
├── config/                         # Kustomize / CRD / RBAC manifests
├── test/e2e/                       # Kind cluster E2E tests
├── Makefile                        # Standard Makefile (unavailable on Windows, see below)
└── Dockerfile
```

## Development & Testing

### Windows Notes

The project is developed on Windows, where `make` is unavailable — call the Go toolchain directly:

```powershell
# Build
go build ./...

# Static analysis
go vet ./...

# Regenerate CRD / RBAC / DeepCopy (controller-gen; on Windows use the full module paths)
$gopath = $(go env GOPATH)
& "$gopath\bin\controller-gen" object rbac:roleName=manager-role crd `
  paths="kubetask.io/kubetask/api/v1/...;kubetask.io/kubetask/internal/controller/..." `
  output:crd:artifacts:config=config/crd/bases
```

### Running Tests

Tests use envtest (etcd + kube-apiserver). Prepare the binaries and set `KUBEBUILDER_ASSETS` first:

```powershell
go install sigs.k8s.io/controller-runtime/tools/setup-envtest@release-0.23
& "$(go env GOPATH)\bin\setup-envtest" use 1.35.0 --bin-dir bin/k8s -p path

$env:KUBEBUILDER_ASSETS = (Resolve-Path "bin/k8s/k8s/1.35.0-windows-amd64").Path
go test ./... -count=1
```

`internal/testutil` properly cleans up envtest processes on Windows to avoid leaking etcd / kube-apiserver.
Default tests exclude the Kind suite behind the `e2e` build tag and the optional natural Token expiry test.
After frontend changes run `npm test` and `npm run build` in `web/`; see [frontend development](web/README.md).

### Verification Pipeline After Every Edit

```bash
go build ./...
go vet ./...
# Regenerate controller-gen output if CRD types changed
go test ./... -count=1
```

## Roadmap

| Version | Content | Status |
|---------|---------|--------|
| **v0.1.0** | MVP: Task CRD + Controller + REST API + Web UI (same-port bundle) + Helm/k3s deployment sources | ✅ Core implemented |
| **v0.2.0** | Workflows, auth/multi-tenancy, and notifications | 🚧 Partially complete |
| ↳ | Workflow CRD types, CEL validation, CRD / RBAC / sample generation | ✅ Done |
| ↳ | `internal/workflow` DAG validation, topology, and child Task naming | ✅ Done |
| ↳ | Workflow Reconciler: child Task orchestration, status write-back, failure propagation, `maxParallel` throttling, deletion cleanup | ✅ Done |
| ↳ | Workflow HTTP API and frontend DAG view (list/detail, Dagre layout, state refresh, child Task/log links) | ✅ Done |
| ↳ | ServiceAccount authentication and Web UI Token / SSE support | ✅ Implemented; disabled by default |
| ↳ | RBAC resource authorization | ✅ Integrated with business APIs; local envtest verified |
| ↳ | Helm auth, namespace isolation, API keys, Events auditing | ✅ Implemented; see [configuration](docs/API.md#11-认证配置与路由接入) |
| ↳ | SMTP email, email templates, global webhooks, and a WeCom relay | 🚧 Deployment acceptance pending |
| **v0.3.0** | Multi-cluster management (k3s + ACK cloud-edge), resource-aware and off-peak scheduling, Prometheus + Grafana observability | 📋 Planned |

See [PROJECT_PLAN.md](PROJECT_PLAN.md) for the detailed design.

## License

Copyright 2026.

Licensed under the [Apache License, Version 2.0](http://www.apache.org/licenses/LICENSE-2.0).
