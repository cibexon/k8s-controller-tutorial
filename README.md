# Golang Kubernetes Controller Tutorial

This project is a step-by-step tutorial for DevOps and SRE engineers to learn about building Golang applications and Kubernetes controllers. Each step is implemented as a feature branch and includes a README section with explanations and command history.

## Roadmap

This tutorial guides you through building a production-grade Golang Kubernetes controller, step by step:

1. **Golang CLI Application using Cobra** — Initialize a CLI app with cobra-cli.
2. **Zerolog for Log Levels** — Add structured logging with zerolog.
3. **pflag for Log Level Flags** — Integrate pflag for CLI log level flags.
4. **FastHTTP Server Command** — Add a server command with configurable port and log level.
5. **Makefile, Dockerfile, and GitHub Workflow** — Introduce build automation, secure containerization, CI/CD, and tests.
6. **List Kubernetes Deployments with client-go** — List deployments in the default namespace.
7. **Deployment Informer with client-go** — Watch and log Deployment events.
8. **/deployments JSON API Endpoint** — Serve deployment names as JSON from the informer cache.
9. **controller-runtime Deployment Controller** — Reconcile Deployments and log events.
10. **Leader Election and Metrics** — Add HA and metrics endpoint to the controller manager.
11. **FrontendPage CRD and Advanced Controller** — Define a custom resource and manage Deployments/ConfigMaps.
12. **Platform API (CRUD + Swagger)** — Add RESTful CRUD API and Swagger UI.
13. **MCP Integration** — Integrate MCP server for multi-cluster management.
14. **JWT Authentication** — Secure API endpoints with JWT.
15. **OpenTelemetry Instrumentation** — Add distributed tracing with OpenTelemetry.

---
![logo](docs/img/ctrllogo.png)

## Dev Environment (GitHub Codespaces)
### Recommended way: 
 - 1. develop and test your code with envtest k8s control plane first
 - 2. test controller with local kind cluster 
 - 3. deploy controller as helm chart in production cluster
```sh
#### Install brew
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
eval "$(/home/linuxbrew/.linuxbrew/bin/brew shellenv)"
### Install kind
brew install kind
### Install K9S for cluster management
curl -sS https://webi.sh/k9s | sh
### Create kind cluster
kind create cluster
### Add some usefull aliases
alias kk="EDITOR='code --wait' k9s"
alias k=kubectl
## Run complete controller setup
 go run main.go --log-level trace --kubeconfig  ~/.kube/config server --enable-leader-election=1 --enable-mcp --jwt-secret "your-strong-secret" 
```

## Step 1: Golang CLI Application using Cobra

- Initialized a new CLI application using [cobra-cli](https://github.com/spf13/cobra).
- Provides a basic command-line interface.

**Usage:**
```sh
git switch feature/step1-cobra-cli
go run main.go
```

**Features:**
- Basic CLI structure for future extension.

---

## Step 2: Zerolog for Log Levels

- Integrated [zerolog](https://github.com/rs/zerolog) for structured logging.
- Supports log levels: info, debug, trace, warn, error.

**Usage:**
```sh
git switch feature/step2-zerolog-logging
go run main.go 
```

**Features:**
- Structured logging with multiple log levels.

---

## Step 3: pflag for Log Level Flags

- Added [pflag](https://github.com/spf13/pflag) to support a `--log-level` flag.
- Users can set log level via CLI flag.

**Usage:**
```sh
git switch feature/step3-pflag-loglevel
go run main.go --log-level debug
```

**Features:**
- Configurable log level via CLI flag.

---

## Step 4: FastHTTP Server Command with Log Level Flag

- Added a new `server` command using [fasthttp](https://github.com/valyala/fasthttp).
- The command starts a FastHTTP server with a configurable port (default: 8080).
- Supports the `--log-level` flag for controlling log verbosity.
- Uses zerolog for logging.

**Usage:**
```sh
git switch feature/step4-fasthttp-server
go run main.go server --port 8080 --log-level debug
```

**Features:**
- FastHTTP server runs on a configurable port.
- Responds to all requests with "Hello from FastHTTP!".
- Supports configurable log verbosity via the `--log-level` flag.

---

## Step 5: Makefile, Dockerfile and GitHub workflow

This step introduces the Makefile for build automation, a distroless Dockerfile for secure containerization, a GitHub workflow for CI/CD, and initial test coverage to ensure code quality and deployment readiness.

**Usage:**
```sh
git switch feature/step5-makefile-docker-ci
make test
make build
```

**Features:**
- Automated build and test workflow.
- Secure containerization with distroless Dockerfile.
- CI/CD integration with GitHub Actions.

---

## Step 6: List Kubernetes Deployments with client-go

- Added a new `list` command using [k8s.io/client-go](https://github.com/kubernetes/client-go).
- Lists deployments in the default namespace.
- Supports a `--kubeconfig` flag to specify the kubeconfig file for authentication.
- Uses zerolog for error logging.

**Usage:**
```sh
git switch feature/step6-list-deployments 
go run main.go --log-level debug --kubeconfig ~/.kube/config list
```

**Features:**
- Connects to a Kubernetes cluster using kubeconfig.
- Lists all deployments in the `default` namespace.

---

## Step 7: Deployment Informer with client-go

- Added a Go function to start a shared informer for Deployments in the default namespace using [k8s.io/client-go](https://github.com/kubernetes/client-go).
- The function supports both kubeconfig and in-cluster authentication:
  - If inCluster is true, uses in-cluster config.
  - If kubeconfig is set, uses the provided path.
  - One of these must be set; there is no default to `~/.kube/config`.
- Logs add, update, and delete events for Deployments using zerolog.

**Usage:**
```bash
git switch feature/step7-informer
go run main.go --log-level trace --kubeconfig ~/.kube/config server
```

**Features:**
- Watches for Deployment events (add, update, delete) in the `default` namespace.
- Logs all relevant events for observability.

---

## Step 8: /deployments JSON API Endpoint

- Added a `/deployments` endpoint to the FastHTTP server.
- Returns a JSON array of deployment names from the informer's cache (default namespace).
- Uses the informer's local cache, not a live API call.

**Usage:**
```sh
git switch feature/step8-api-handler

go run main.go --log-level trace --kubeconfig ~/.kube/config server

curl http://localhost:8080/deployments
# Output: ["deployment1","deployment2",...]
```

**Features:**
- Serves a JSON array of deployment names from the informer cache.
- Fast and efficient; does not query the Kubernetes API for each request.

---

### Request ID Logging and Tracing

- Each HTTP request handled by the FastHTTP server now generates a unique request ID (UUID).
- The request ID is included in all logs for that request, making it easy to trace and correlate logs.
- The request ID is also returned in the `X-Request-ID` response header for every HTTP response.

**Example:**
```sh
curl -i http://localhost:8080/deployments
# ...
# X-Request-ID: 123e4567-e89b-12d3-a456-426614174000
# ...
```

This feature improves observability and debugging for all API endpoints.

---

## Step 9: controller-runtime Deployment Controller

- Integrated [controller-runtime](https://github.com/kubernetes-sigs/controller-runtime) into the project.
- Added a deployment controller that logs each reconcile event for Deployments in the default namespace.
- The controller is started alongside the FastHTTP server.

**Usage:**
```sh
git switch feature/step9-controller-runtime

go run main.go --log-level trace --kubeconfig  ~/.kube/config server
```

**Features:**
- Runs a controller for Deployments using controller-runtime's manager.
- Logs every reconcile event (creation, update, deletion) for Deployments.

---

## Step 10: Leader Election and Metrics for Controller Manager

- Added leader election support using a Lease resource (enabled by default, can be disabled with a flag).
- Added a flag to set the metrics port for the controller manager.
- Both features are configurable via CLI flags.

**New flags:**
- `--enable-leader-election` (default: true) — Enable/disable leader election for the controller manager.
- `--metrics-port` (default: 8081) — Port for controller manager metrics endpoint.

**Features:**
- Ensures only one instance of the controller manager is active at a time (HA support).
- Exposes controller metrics on the specified port.

**Usage:**
```sh
git switch feature/step10-leader-election 

go run main.go server --enable-leader-election=false --metrics-port=9090
```
---

## Step 11: FrontendPage CRD and Advanced Controller Implementation

- Added the Go type for the FrontendPage custom resource in `pkg/apis/frontend/v1alpha1/frontendpage_types.go`.
- Created `groupversion_info.go` to define the group, version, and scheme for the CRD.
- Used [controller-gen](https://github.com/kubernetes-sigs/controller-tools) to generate CRD manifests and deepcopy code.
- Implemented a controller for the FrontendPage CRD using controller-runtime in `pkg/ctrl/frontendpage_controller.go`.
- The controller watches FrontendPage resources and manages both a Deployment and a ConfigMap:
  - Creates/updates a ConfigMap containing the `spec.contents` from the FrontendPage CR.
  - Creates/updates a Deployment that mounts the ConfigMap as a volume and uses the image/replicas from the CR spec.
  - Cleans up both the Deployment and ConfigMap when the FrontendPage is deleted.
- Registered and started the controller with the manager in `cmd/server.go`:

```go
if err := ctrl.SetupFrontendPageController(mgr); err != nil {
    log.Error().Err(err).Msg("Failed to add FrontendPage controller")
    os.Exit(1)
}
```

**Features:**
- Defines the FrontendPage CRD structure and registers it with the Kubernetes API machinery.
- Generates the CRD YAML and deepcopy methods required for Kubernetes controllers.
- Reconciles FrontendPage resources to ensure a matching Deployment and ConfigMap exist in the cluster.
- Updates the Deployment and ConfigMap if the FrontendPage spec changes.
- Handles creation, update, and cleanup logic for Deployments and ConfigMaps owned by FrontendPage resources.

**Usage:**
```sh
git switch feature/step11-frontendpage-crd 
# Add Go types and group version info for FrontendPage (done already)
# (edit pkg/apis/frontend/v1alpha1/frontendpage_types.go and groupversion_info.go) (done already)

# Run controller-gen to generate CRD and deepcopy code
controller-gen crd:crdVersions=v1 paths=./pkg/apis/... output:crd:dir=./config/crd object paths=./pkg/apis/...

# Scaffold and implement the advanced FrontendPage controller
# created pkg/ctrl/frontendpage_controller.go and implemented controller logic for Deployment and ConfigMap management
# registered the controller in cmd/server.go

# Run the server to start the controller
go run main.go --log-level trace --kubeconfig  ~/.kube/config server
```

---

## Step 12: Platform API (CRUD + Swagger)

- Added RESTful CRUD API endpoints for the FrontendPage CRD using FastHTTP and fasthttprouter.
- API handlers use the controller-runtime client to create, update, delete, and list FrontendPage resources in Kubernetes, triggering reconciliation.
- Integrated [Swagger](https://swagger.io/) documentation and served Swagger UI for easy API exploration.
- All API endpoints are under `/api/frontendpages`.

**Usage:**
```sh
git switch feature/step12-platform-api 
go run main.go --log-level trace --kubeconfig  ~/.kube/config server

curl -X POST http://localhost:8080/api/frontendpages -H 'Content-Type: application/json' -d '{"metadata":{"name":"my-page"},"spec":{"contents":"<h1>Hello</h1>","image":"nginx:latest","replicas":2}}'
curl http://localhost:8080/api/frontendpages
curl http://localhost:8080/api/frontendpages/my-page
curl -X PUT http://localhost:8080/api/frontendpages/my-page -H 'Content-Type: application/json' -d '{"spec":{"contents":"<h1>Updated</h1>","image":"nginx:alpine","replicas":1}}'
curl -X DELETE http://localhost:8080/api/frontendpages/my-page
```
- Visit `http://localhost:8080/swagger/index.html` for interactive API docs.

**Features:**
- Exposes CRUD API for FrontendPage resources, backed by Kubernetes CRDs and controller logic.
- Provides OpenAPI/Swagger docs and UI for easy testing and documentation.

---

## Step 13: MCP Integration

- Integrated [MCP (Multi-Cluster Platform)](https://github.com/mark3labs/mcp-go) server into the project.
- MCP server can be enabled with the `--enable-mcp` flag and runs on a configurable port (default: 9090).
- MCP server runs alongside the FastHTTP API server and controller-runtime manager.
- Provides a real-time event stream and management interface for Kubernetes resources via the MCP protocol.

**Usage:**
```sh
git switch feature/step13-mcp-integration 

go run main.go server --log-level trace --enable-mcp --mcp-port 9090
# MCP server will be available on http://localhost:9090
```
- Use an MCP client or compatible tool to connect and invoke registered tools.

**Features:**
- Enables external systems to interact with the controller via the MCP protocol (list/create FrontendPages, etc.).
- SSE mode provides real-time updates for tool execution.

---

## Step 14: JWT Authentication

- Added JWT authentication middleware to protect all `/api/frontendpages` endpoints.
- Only requests with a valid JWT in the `Authorization: Bearer <token>` header are allowed.
- Added a `/api/token` endpoint for local testing, which issues a JWT for a test user (valid for 1 hour).
- Uses a hardcoded secret for development (update for production use).

## Running with JWT Secret

To start the server with a custom JWT secret, use the `--jwt-secret` flag:

```sh
go run main.go --log-level trace --kubeconfig  ~/.kube/config server --enable-leader-election=0 --jwt-secret "your-strong-secret"
```
This secret will be used for signing and validating JWT tokens. Make sure to use a strong, unique value in production environments.

**Usage:**
```sh
git switch feature/step14-jwt-auth
go run main.go --log-level trace --kubeconfig  ~/.kube/config server
git switch feature/step14-jwt-auth
go run main.go --log-level trace --kubeconfig  ~/.kube/config server
# Obtain a JWT token (for dev/testing)
curl -X POST http://localhost:8080/api/token
# Response: {"token":"<JWT>"}

# Use the token to access protected endpoints
TOKEN=$(curl -s -X POST http://localhost:8080/api/token | jq -r .token)
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/frontendpages
```

**Features:**
- Secures the platform API with JWT authentication.
- Provides a simple way to test authentication locally.

---

## Step 15: OpenTelemetry Instrumentation

- Added basic OpenTelemetry tracing to the API server.
- Tracing is initialized at startup with a stdout exporter (for local/dev).
- All `/api/frontendpages` handlers create a span for each request, enabling distributed tracing and observability.
- Tracing code is organized in the new `telemetry` package.

**Usage:**
- Run the server as usual. Trace data will be printed to stdout for each API call.
- Example output:
  ```
  SpanData{SpanContext: ... Name: ListFrontendPages ...}
  ```
- Integrate with Jaeger, OTLP, or other exporters for production as needed.

**Features:**
- Provides distributed tracing for API requests, making it easier to debug and monitor the system
- Add OpenTelemetry dependencies and telemetry package
- Initialize tracing at server startup
- Instrument all /api/frontendpages handlers with spans

## Running Tests

This project uses [envtest](https://book.kubebuilder.io/reference/envtest.html) and [gotestsum](https://github.com/gotestyourself/gotestsum) for robust, CI-friendly testing.

- To run all tests:
  ```sh
  make test
  ```
  This will automatically download the required Kubernetes API server binaries, set up envtest, and run all tests with gotestsum. A JUnit XML report will be generated as `report.xml`.

- To run tests with coverage:
  ```sh
  make test-coverage
  ```
  This will generate a coverage report as `coverage.out`.

---

## License

MIT License. See [LICENSE](LICENSE) for details. 