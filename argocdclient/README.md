[![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient) [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient)
# ArgoCD Client

A Go client library for interacting with the ArgoCD API. This package retrieves ArgoCD application data and manifests, lists Applications, reports the status of every Argo Rollout of an Application or of those grouped by correlation ID, and runs Rollout actions on the ArgoCD instance an application routes to. Reads retry on transient failures and HTTP failures that are not retried surface as a typed error.

## Features

- **Retry Logic**: Built-in exponential backoff retry strategy for network failures and server errors (5xx)
- **Typed Errors**: HTTP failures that are not retried return `*APIError` and match the sentinels `ErrPermissionDenied`, `ErrNotFound` and `ErrConflict` with `errors.Is`; GETs retry transient failures (network errors, 429 and 5xx other than 501)
- **Configuration Management**: Environment variable-based configuration with validation
- **Application Data**: Retrieve ArgoCD application information with soft refresh
- **Manifest Retrieval**: Get application manifests for specific revisions
- **Application Listing**: List the namespace and name of every Application a token can see, for a scan of a whole ArgoCD instance
- **Rollout Status**: List every Argo Rollout of an Application, or only those that carry a correlation ID, with health, phase, step index, canary weight and step plugin statuses
- **Routed Resource Actions**: Run `abort`, `promote-full`, `retry` and `resume` on a Rollout through a `Router` that always uses the token of the instance the application routes to, and refuses when that instance is not configured

## Installation

```bash
go get github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient
```

## Configuration

The client uses environment variables for configuration:

| Environment Variable | Description | Required |
|---------------------|-------------|----------|
| `ARGOCD_SERVER` | ArgoCD server URL (e.g., `https://argocd.example.com`) | Yes |
| `ARGOCD_AUTHTOKEN` | Bearer token for authentication | Yes |

## Usage

### Basic Setup

```go
package main

import (
    "fmt"
    "log"
    "github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient"
)

func main() {
    // Load configuration from environment variables
    config, err := argocdclient.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    // Create a new client
    client := argocdclient.NewClient(config)

    // Or create config manually for testing purposes
    manualConfig := &argocdclient.Config{
        ServerUrl: "https://argocd.example.com",
        AuthToken: "your-bearer-token",
    }
    manualClient := argocdclient.NewClient(manualConfig)
}
```

### Get Application Data

```go
// Get current application data with soft refresh
appData, err := client.GetApplication("my-application")
if err != nil {
    log.Fatal("Failed to get application:", err)
}

fmt.Printf("Application sync status: %v\n", appData["status"])
fmt.Printf("Application health: %v\n", appData["health"])
```

### Get Application Manifests

```go
// Get manifests for the latest revision
manifests, err := client.GetManifests("", "my-application")
if err != nil {
    log.Fatal("Failed to get manifests:", err)
}

// Get manifests for a specific revision
manifests, err := client.GetManifests("abc123def456", "my-application")
if err != nil {
    log.Fatal("Failed to get manifests:", err)
}

for i, manifest := range manifests {
    fmt.Printf("Manifest %d:\n%s\n\n", i+1, manifest)
}
```

## Usage with Interfaces

`NewClient` returns the concrete `*Client`. Consumers that want to substitute a test
double define a small interface with only the methods they call and accept it in their
constructors:

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient"
)

// applicationReader is the part of *argocdclient.Client this consumer uses.
type applicationReader interface {
    GetApplicationWithContext(ctx context.Context, argoAppName string) (map[string]interface{}, error)
    GetManifestsWithContext(ctx context.Context, revision, argoAppName string) ([]string, error)
}

func printSyncStatus(ctx context.Context, reader applicationReader, appName string) error {
    appData, err := reader.GetApplicationWithContext(ctx, appName)
    if err != nil {
        return err
    }
    fmt.Printf("Application sync status: %v\n", appData["status"])
    return nil
}

func main() {
    config := &argocdclient.Config{
        ServerUrl: "https://argocd.example.com",
        AuthToken: "your-bearer-token",
    }
    client := argocdclient.NewClient(config)
    if err := printSyncStatus(context.Background(), client, "my-application"); err != nil {
        log.Fatal("Failed to get application:", err)
    }
}
```

## API Reference

### Types

#### Config

```go
type Config struct {
    ServerUrl string // ArgoCD server URL (required)
    AuthToken string // Bearer token for authentication (required)
}
```

### Functions

#### LoadConfig() (*Config, error)

Loads configuration from environment variables and validates required fields (ServerUrl and AuthToken).

**Returns:**
- `*Config`: Populated configuration struct
- `error`: Validation or binding error

#### LoadConfigFromViper(vp *viper.Viper) (*Config, error)

Loads configuration from a caller-provided viper instance — useful for tests,
secret-manager-backed values, or applications that already manage configuration
through a shared viper:

```go
v := viper.New()
v.Set("server_url", "https://argocd.example.com")
v.Set("auth_token", tokenFromVault) // no env mutation needed

config, err := argocdclient.LoadConfigFromViper(v)
```

The function does NOT call `BindEnv` / `AutomaticEnv` on the passed-in viper —
the caller owns env binding. Returns `ErrNilViper` if `vp` is nil. For the
default env-binding behaviour, use `LoadConfig()`.

#### (c *Client) GetApplication(argoAppName string) (map[string]interface{}, error)

Retrieves ArgoCD application data for the specified application name using the configured client.

**Parameters:**
- `argoAppName`: Name of the ArgoCD application

**Returns:**
- `map[string]interface{}`: Application data as parsed JSON
- `error`: Request or parsing error

#### (c *Client) ListApplications(ctx context.Context) ([]ApplicationRef, error)

Returns every Application the token can see as an `ApplicationRef{Namespace, Name}`,
sorted by name, then namespace. It sends one
`GET /api/v1/applications?fields=items.metadata.name,items.metadata.namespace`, so the
response carries only names and namespaces. An empty result is an empty, non-nil slice
and a `nil` error.

ArgoCD answers HTTP 200, not HTTP 403, and leaves out each Application the token may
not get. So a token with no such policy gets an empty list, and a token scoped to some
projects gets a short list. Neither is an error, and the result does not show which
case applies. Errors wrap `*APIError` (see [Error Handling](#error-handling)).

When ArgoCD has `application.namespaces` set, the list also holds Applications outside
the control-plane namespace, and a name can repeat. `ListRollouts`, `GetLiveResource`
and `Router` read only Applications in the control-plane namespace, so a caller skips
any other Application on purpose. The caller knows its install namespace.


#### (c *Client) GetRevisionMetadata(ctx context.Context, appName, revision string) (RevisionMetadata, error)

Returns the commit metadata ArgoCD reports for `revision` in the Git repository of the Application's source:
`RevisionMetadata{Author, Date, Tags, Message}`, from one
`GET /api/v1/applications/{appName}/revisions/{revision}/metadata`. `revision` must be a commit SHA of at least 7 hex
digits (SHA-1 or SHA-256), the only form ArgoCD resolves here; an empty `appName`, or any other `revision` (a branch, a
tag, a chart version), is an error and sends no request.

`Date` is the git author timestamp (`%at`) at one-second resolution, not the committer date: commits in the same second
share a `Date`, and a rebased or cherry-picked commit keeps its original author date, so `Date` is not guaranteed to
follow history order. ArgoCD sends the Unix epoch (`1970-01-01T00:00:00Z`) when it cannot read the timestamp; treat it
and the zero `Date` as unknown. For a multi-source Application ArgoCD uses the first entry of `spec.sources` (this
client sends no `sourceIndex`).

Errors: a 500 is returned at once as `*APIError`, not retried. ArgoCD answers 500 for a commit the repository does not
have (each attempt makes the repo-server fetch the repository again) and for a Helm or OCI first source, but also when
the repo-server fails to list the repository's refs or to fetch it (gRPC Internal or Unknown, both HTTP 500), so a 500
can clear on a later call: retry it on your own schedule if the caller can wait. HTTP
403 matches `ErrPermissionDenied` (also an Application that does not exist), HTTP 404 `ErrNotFound` (the repository was
not found); a cancelled or expired `ctx` returns the context error.

#### (c *Client) GetManifests(revision, argoAppName string) ([]string, error)

Retrieves application manifests from ArgoCD for the specified application and revision using the configured client.

**Parameters:**
- `revision`: Git revision to get manifests for (empty string for latest)
- `argoAppName`: Name of the ArgoCD application

**Returns:**
- `[]string`: Array of manifest YAML strings
- `error`: Request or parsing error

#### Context-aware variants

Each of the above methods has a `*WithContext` variant that accepts a
`context.Context` as the first argument. See the [Context Support](#context-support)
section above for details and the recommended usage pattern.

- `(c *Client) GetApplicationWithContext(ctx context.Context, argoAppName string) (map[string]interface{}, error)`
- `(c *Client) GetManifestsWithContext(ctx context.Context, revision, argoAppName string) ([]string, error)`
- `(c *Client) GetArgoApplicationResourceTreeWithContext(ctx context.Context, argoAppName string) (map[string]interface{}, error)`

#### Rollout and action API

- `const CorrelationIDLabel = "mycarrier.tech/correlationId"`: the Rollout label that carries the correlation ID
- `type ResourceRef struct{ Group, Version, Kind, Namespace, Name string }`: identifies a live resource in an Application
- `type HealthStatus string`: ArgoCD health code (`HealthStatusHealthy`, `HealthStatusProgressing`, `HealthStatusSuspended`, `HealthStatusDegraded`, `HealthStatusMissing`, `HealthStatusUnknown`)
- `type RolloutPhase string`: Argo Rollouts `status.phase` (`RolloutPhaseHealthy`, `RolloutPhaseProgressing`, `RolloutPhasePaused`, `RolloutPhaseDegraded`)
- `type StepPluginPhase string`: step plugin phase (`StepPluginPhaseRunning`, `StepPluginPhaseSuccessful`, `StepPluginPhaseFailed`, `StepPluginPhaseError`)
- `type StepPluginOperation string`: step plugin operation (`StepPluginOperationRun`, `StepPluginOperationTerminate`, `StepPluginOperationAbort`)
- `type StepPluginStatus struct{ Index int32; Name string; Operation StepPluginOperation; Phase StepPluginPhase; Message string }`: one entry of `status.canary.stepPluginStatuses`
- `type RolloutStatus struct{ ... }`: combined resource-tree and live state of one Rollout (see [Argo Rollouts](#argo-rollouts))
- `(c *Client) ListRollouts(ctx context.Context, appName string) ([]RolloutStatus, error)`: every Rollout of an Application, labeled or not, sorted by namespace then name
- `(c *Client) ListRolloutGroup(ctx context.Context, appName, correlationID string) ([]RolloutStatus, error)`: `ListRollouts` filtered on the correlation ID label
- `(c *Client) GetLiveResource(ctx context.Context, appName string, ref ResourceRef) ([]byte, error)`: the live manifest (JSON) of any resource `ref` can name, including core-group kinds such as a ConfigMap (leave `ref.Group` empty). A 2xx answer whose manifest is absent or null yields an empty slice and a nil error; callers decoding it must handle that. An empty `appName` or `ref.Name` is an error and sends no request. `appName` and every `ref` field are escaped, so names with `/`, `?`, `&`, `#` or spaces are sent intact. HTTP 404 and HTTP 400 "not found as part of application" match `ErrNotFound`; HTTP 403 matches `ErrPermissionDenied`; a cancelled or expired `ctx` returns the context error (`errors.Is(err, context.Canceled)`), never an ArgoCD error
- `type ResourceAction string`: `ActionAbort`, `ActionPromoteFull`, `ActionRetry`, `ActionResume`
- `type Router struct{ ... }`: one `Client` per configured `Instance`
- `NewRouter(configs map[Instance]*Config) *Router`: builds a `Router`; nil or incomplete configs leave an instance unconfigured
- `(r *Router) ClientFor(appName string) (*Client, error)`: the client of the instance `appName` routes to, or `ErrInstanceNotConfigured`
- `(r *Router) ListRolloutGroup(ctx context.Context, appName, correlationID string) ([]RolloutStatus, error)`: `ClientFor` followed by `Client.ListRolloutGroup`
- `(r *Router) RunResourceAction(ctx context.Context, appName string, ref ResourceRef, action ResourceAction) error`: runs an action on the routed instance
- `type APIError struct{ StatusCode int; Body string }`: returned for an HTTP status of 400 and above that is not retried (see [Error Handling](#error-handling))
- `ErrPermissionDenied`, `ErrNotFound`, `ErrConflict`, `ErrInstanceNotConfigured`: sentinel errors (see [Error Handling](#error-handling))

## Instance Routing

MyCarrier runs three ArgoCD control planes (DEV / MGMT / PROD). The
`RouteInstance(appName)` helper classifies an ArgoCD application name to
the correct control plane so the caller can pick the matching
`(server, token)` pair from environment-scoped configuration.

### Routing rules (priority order)

| # | Pattern in `appName` | Instance | Use case |
|---|---|---|---|
| 1 | contains `-offload-` | `InstanceDev` | Legacy feature offload (any env shape) |
| 2 | prefix `development-dev-` or `development-preprod-` | `InstanceMgmt` | Management-instance non-prod: legacy dev / preprod |
| 3 | prefix `labs-lab-dev-` or `labs-lab-preprod-` | `InstanceMgmt` | Labs-cluster apps (`labs-<env>-<svc>`), registered on the management Argo CD (the retired `development-lab-*` names now fall through to `InstanceDev`) |
| 4 | prefix `production-prod-`, `production-dev-` or `production-preprod-` | `InstanceMgmt` | Prod cluster apps |
| 5 | suffix `-prod` (NOT `-preprod`) | `InstanceProd` | New `mc-environment` scheme prod |
| 6 | _otherwise_ (default) | `InstanceDev` | New `mc-environment` scheme dev / preprod / feature |

Empty `appName` returns `InstanceDev`. The `-preprod` carve-out for rule
5 prevents preprod app names from mis-routing to PROD even though they
match `-prod` as a substring.

Names with the retired legacy prod prefix match no rule. They get `InstanceDev`,
or `InstanceProd` when they end in `-prod` (not `-preprod`). See the repository
README's Breaking changes.

The `Instance.String()` method returns the canonical short label
(`DEV` / `MGMT` / `PROD`), or `UNKNOWN` for any unmapped value so
operators reading logs aren't misled when an unmapped int slips
through. These strings are used as env-var suffixes
(e.g. `ARGOCD_SERVER_DEV`) and observability tags.

**API shape note.** `Names.ArgoCDAppName` is a *method* on `Names`
because its input is the canonical service form — binding it to the
struct enforces the precondition that the caller has already routed the
raw repo identifier through `FromRaw`. `RouteInstance`, by contrast, is
a *free function* because its input is an arbitrary ArgoCD application
name arriving from heterogeneous sources (ArgoCD webhooks, GitOps
events, CLI tools) that are not bound to a canonical struct. Keeping
routing free-function avoids forcing every caller to construct a
`Names` they don't otherwise need.

### Worked examples

| `appName` | `RouteInstance` | Reason |
|---|---|---|
| `mycarrier-frontend-offload-feature20` | `InstanceDev` | rule 1 (offload) |
| `development-dev-mycarrier-frontend` | `InstanceMgmt` | rule 2 |
| `development-preprod-mycarrier-frontend` | `InstanceMgmt` | rule 2 |
| `labs-lab-dev-pythonexample` | `InstanceMgmt` | rule 3 |
| `labs-lab-dev-pythonexample-offload-feature1` | `InstanceDev` | rule 1 (offload) |
| `production-prod-mycarrier-frontend` | `InstanceMgmt` | rule 4 |
| `mycarrier-frontend-prod` | `InstanceProd` | rule 5 |
| `mycarrier-frontend-preprod` | `InstanceDev` | rule 5 carve-out → default |
| `mycarrier-frontend-dev` | `InstanceDev` | default |
| `mycarrier-frontend-feature20` | `InstanceDev` | default (new scheme feature) |
| `""` | `InstanceDev` | empty fallback |

```go
appName := "mycarrier-frontend-prod"
instance := argocdclient.RouteInstance(appName)
fmt.Println(instance)        // InstanceProd
fmt.Println(instance.String()) // "PROD"
// Caller then reads ARGOCD_SERVER_PROD / ARGOCD_AUTHTOKEN_PROD.
```

## Argo Rollouts

`ListRollouts(ctx, appName)` returns the status of every Argo Rollout in an
Application, labeled or not. `ListRolloutGroup(ctx, appName, correlationID)` returns
only those whose `mycarrier.tech/correlationId` label (`CorrelationIDLabel`) equals
`correlationID`; it is `ListRollouts` plus that filter. Both are available on `Client`;
`ListRolloutGroup` is also on `Router`, which routes `appName` to its instance and
delegates. `ListRollouts` and `ListApplications` are `Client` methods only: a caller
that scans a whole instance (it has no application name to route on yet) builds one
`Client` per instance with `NewClient`. `Router` sends an action to the instance that
`RouteInstance(appName)` picks, and that is not always the instance that listed the
name. So before it acts on a Rollout it found in a scan, the caller checks that
`RouteInstance(appName)` is the scanned instance. When it is not, the caller does not
act, and reports that Rollout as one it cannot act on. Names that route elsewhere but
need no action are not an error.

The call works in these steps:

1. An empty `appName` returns an error; `ListRolloutGroup` also rejects an empty `correlationID`, so unlabeled Rollouts are never matched by it.
2. It reads the Application's resource tree
   (`GET /api/v1/applications/{app}/resource-tree`) and keeps the nodes with group
   `argoproj.io` and kind `Rollout` that have a `uid`. Tree nodes carry no labels.
   ArgoCD adds a node without a `uid` for a managed Rollout that does not exist in the
   cluster (not yet created, rejected by admission, or deleted out of band).
3. For each Rollout node it reads the live manifest
   (`GET /api/v1/applications/{app}/resource`). A Rollout with no live object (not yet
   created, or deleted since ArgoCD last refreshed the tree) is skipped; any other
   failure to read a live Rollout fails the whole call.
4. `ListRolloutGroup` keeps the Rollouts whose label matches; `ListRollouts` keeps all. Both return them sorted by namespace, then name. When none are left, the result is an empty, non-nil slice and the error is `nil`.

HTTP answers of 400 or above from the resource tree and live reads that are not retried wrap
`*APIError`, so `errors.As` gives the status and body and `errors.Is` reaches
`ErrPermissionDenied`. A missing Application surfaces as `ErrPermissionDenied` (HTTP 403),
because ArgoCD answers 403 for an Application that does not exist when no project is sent. An
Application that exists only outside the control-plane namespace also surfaces as
`ErrPermissionDenied`, because the call names no namespace. When the control-plane namespace
holds an Application of the same name, the call reads that one and returns no error. A
live-read error names the Rollout (`<namespace>/<name>`). Retried statuses return the untyped
give-up error described in [Error Handling](#error-handling). Decode errors, transport errors
the retry client does not retry (such as TLS verification failures) and context cancellation
are returned wrapped as-is.

### RolloutStatus

| Field | Source | Description |
|-------|--------|-------------|
| `Ref` | resource tree | Group, version, kind, namespace and name of the Rollout |
| `Health` | resource tree | ArgoCD health code (`health.status`) |
| `Message` | resource tree | ArgoCD health message (`health.message`) |
| `Phase` | live Rollout | `status.phase` |
| `CurrentStepIndex` | live Rollout | `status.currentStepIndex`; `nil` when unset |
| `Aborted` | live Rollout | `status.abort` |
| `CanaryWeight` | live Rollout | Percentage of traffic on the canary, see below |
| `StepPluginStatuses` | live Rollout | `status.canary.stepPluginStatuses` (index, name, operation, phase, message, `FinishedAt`: the entry's `finishedAt`, `nil` while it runs) |
| `CanarySteps` | live Rollout | `spec.strategy.canary.steps` by index: each step's `SetWeight` (0 when it sets none) and `Waits` (true for a `pause`, `analysis`, `experiment` or `plugin` step) and `UntimedPause` (true for a `pause` step with no `duration`, which waits for a person to promote it; `duration: 0` is a timed pause and gives false); `nil` without a canary strategy. An abort resets `CurrentStepIndex` and `CanaryWeight` but not these. With `StepPluginStatuses` they prove that the Rollout moved past every step before a plugin step that has a `Run` entry, and nothing about a later step: a Rollout can stay on a `setWeight` or `setCanaryScale` step until its canary pods are available, and the controller completes at most one step per reconcile. The controller completed those steps unless a person moved `currentStepIndex` past one, for example with Argo CD's `skip-current-step` action, or a promote of a Rollout that has no pause condition or waits on an inconclusive step analysis |
| `PausedAt` | live Rollout | `lastTransitionTime` of the `Paused` condition while it is `True`, else `nil`. The condition is also `True` for a manual pause (`spec.paused`) or an inconclusive background analysis, so `PausedAt` alone does not prove the Rollout reached a pause step. An abort resets `pauseConditions` but stops updating this condition, so after an abort it tells when a pause still in effect at the abort began; `nil` then means no pause was in effect. The time has one-second resolution |
| `UID` | live Rollout | `metadata.uid` |
| `StableRS` | live Rollout | `status.stableRS` |
| `CurrentPodHash` | live Rollout | `status.currentPodHash` |
| `Labels` | live Rollout | `metadata.labels` |
| `Annotations` | live Rollout | `metadata.annotations`; may include `kubectl.kubernetes.io/last-applied-configuration`, so do not log or forward the map wholesale |
| `IstioVirtualServices` | live Rollout | raw VirtualService names (bare, or `name.namespace`, optionally `.cluster.local`; split before use as `ResourceRef.Name`) from `trafficRouting.istio.virtualService.name`, then `trafficRouting.istio.virtualServices[].name`, de-duplicated; empty when neither is set |
| `ManagedRoutes` | live Rollout | `trafficRouting.managedRoutes[].name`; empty when none |
| `Strategy` | live Rollout | `RolloutStrategyCanary` ("canary") or `RolloutStrategyBlueGreen` ("blueGreen") by which `spec.strategy` block is present; empty when neither. When both blocks are present (the API server accepts it; the Argo Rollouts controller marks it InvalidSpec and its Phase is Degraded), it is "canary" |
| `Generation` | live Rollout | `metadata.generation` |
| `ObservedGeneration` | live Rollout | `status.observedGeneration` as Argo Rollouts writes it (a string). For a Rollout with an inline pod template, the status reflects the current spec only when it equals `strconv.FormatInt(Generation, 10)`; `StatusCurrent()` checks this. It does not cover `spec.workloadRef` Rollouts: a change to the referenced Deployment only patches the `rollout.argoproj.io/workload-generation` annotation and does not move `metadata.generation`; Argo tracks that in `status.workloadObservedGeneration`, which this type does not expose. A missing or empty value reports false (not reconciled), so bound any retry on it |

Argo Rollouts keeps one step plugin entry per step and operation: an abort or a full
promotion adds an `Abort` or `Terminate` entry (same index and name) next to the step's
`Run` entry. An empty `Phase` on a `Run` entry means the plugin is globally disabled.

### CanaryWeight

`CanaryWeight` is the traffic share of the canary. For a canary with traffic routing it is the
weight the router reports. Without traffic routing it is the current step's `setWeight` (the
desired weight), whereas `kubectl argo rollouts` reports the ratio of available canary replicas.
The precedence:

1. The Rollout has no canary strategy (for example blue-green): `0`.
2. The Rollout is aborted (`status.abort`): the canary weight in `status.canary.weights` when a
   traffic router is configured and reports one, otherwise `0`. The controller steps the
   reported weight down to `0` after an abort (gradually with `dynamicStableScale`), so wait
   for `0` before treating traffic as moved back to stable.
   A `0` can also mean the controller has not reported weights yet, so a consumer waiting
   for stable traffic should read it together with `Aborted` and `Phase`.
3. There is no current canary step, which means the canary strategy has no steps or
   `currentStepIndex` is past the last step (fully promoted): the max traffic weight,
   `spec.strategy.canary.trafficRouting.maxTrafficWeight`, default `100`. A traffic
   router such as Istio reports a canary weight of `0` after full promotion, so
   `status.canary.weights` is not used here.
4. A traffic router is configured and `status.canary.weights` reports a canary weight:
   that weight.
5. Otherwise: the last `setWeight` step at or before the current step (an unset
   `currentStepIndex` counts as step `0`), or `0` when there is none.

```go
statuses, err := router.ListRolloutGroup(ctx, "mycarrier-frontend-prod", correlationID)
if err != nil {
    log.Fatal(err)
}
for _, s := range statuses {
    fmt.Printf("%s/%s health=%s phase=%s weight=%d%%\n",
        s.Ref.Namespace, s.Ref.Name, s.Health, s.Phase, s.CanaryWeight)
}
```

### Canary traffic evidence

`MovedPastTrafficStep(CanaryEvidence) bool` reports whether what an aborted Rollout's status
still shows proves that it moved past a `setWeight` step above 0, so its canary took traffic
before the abort. Fill `CanaryEvidence` from a `RolloutStatus` (`CanarySteps`,
`StepPluginStatuses`, `CurrentStepIndex`, `Message`, `PausedAt`) or from your own Rollout type,
and name the step plugin whose steps are barriers in `BarrierPlugin`.

The controller completes at most one step per reconcile, and a `setWeight` step completes only
once the canary pods are available and the router weight is verified. So a `setWeight` at index
`i` counts when:

1. `i` is below the index of one of the barrier plugin's `Run` entries, in any phase;
2. `i` is below `CurrentStepIndex` (an abort resets it to `0`, at a pause step before anything
   else runs, so this covers a read before the reset or an abort on a step that is neither a
   pause nor a plugin step);
3. `i` lies after the last passed barrier (from the first step when none passed), at or before
   the first waiting step after it, and either the message is a step analysis abort
   (`Step-based analysis phase error/failed`) or the `Paused` condition turned `True` strictly
   after that barrier finished. The `Paused` term needs a passed barrier.

Trade-offs:
- **Underclaim:** an abort on the `setWeight` step, or after it without a pause, step analysis or
  later `Run` entry that the status still shows, gets no credit. Neither does a pause that began
  in the second the barrier finished (one-second resolution, strict comparison).
- **Overclaim:** a person's pause (`spec.paused`) or an inconclusive background analysis while the
  Rollout still waits on the `setWeight` step also sets the `Paused` condition, so an abort after
  it counts even if the canary pods never became available. So does a person's skip of the
  `setWeight` step (`kubectl argo rollouts promote` or the dashboard's Promote while no pause
  condition is set, the deprecated `--skip-current-step`, Argo CD's `skip-current-step` action):
  the index moves past the step without completing it, and any of the evidence above can then
  credit it.

```go
traffic := argocdclient.MovedPastTrafficStep(argocdclient.CanaryEvidence{
    Steps:              s.CanarySteps,
    BarrierPlugin:      "example/barrier",
    StepPluginStatuses: s.StepPluginStatuses,
    CurrentStepIndex:   s.CurrentStepIndex,
    Message:            s.Message,
    PausedAt:           s.PausedAt,
})
```

## Resource Actions

Rollout actions are reachable only through a `Router`; `Client` has no exported
action method. Because the `Router` picks the client by `RouteInstance(appName)`,
an action is always sent with the token of the instance the application routes to.

The module does not read the per-instance environment variables itself. The caller
loads them into a `map[Instance]*Config`:

```go
configs := map[argocdclient.Instance]*argocdclient.Config{
    argocdclient.InstanceDev: {
        ServerUrl: os.Getenv("ARGOCD_SERVER_DEV"),
        AuthToken: os.Getenv("ARGOCD_AUTHTOKEN_DEV"),
    },
    argocdclient.InstanceMgmt: {
        ServerUrl: os.Getenv("ARGOCD_SERVER_MGMT"),
        AuthToken: os.Getenv("ARGOCD_AUTHTOKEN_MGMT"),
    },
    argocdclient.InstanceProd: {
        ServerUrl: os.Getenv("ARGOCD_SERVER_PROD"),
        AuthToken: os.Getenv("ARGOCD_AUTHTOKEN_PROD"),
    },
}
router := argocdclient.NewRouter(configs)

ref := argocdclient.ResourceRef{
    Group: "argoproj.io", Version: "v1alpha1", Kind: "Rollout",
    Namespace: "default", Name: "my-rollout",
}
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()
err := router.RunResourceAction(ctx, "mycarrier-frontend-prod", ref, argocdclient.ActionAbort)
```

`ctx` is the only deadline for an action: the client sets no timeout of its own and never
retries the POST, so pass a `ctx` with a deadline. A deadline that fires after ArgoCD accepted
the action leaves the outcome unknown, so re-read the Rollout with `ListRolloutGroup` before
acting again.

### Fail-closed routing

`NewRouter` leaves an instance unconfigured when its config is `nil` or has an empty
`ServerUrl` or `AuthToken`. `ClientFor`, `ListRolloutGroup` and `RunResourceAction`
return an error wrapping `ErrInstanceNotConfigured` (naming the application and the
instance) for an application that routes to an unconfigured instance. No HTTP call is
made and no other instance is used as a fallback. For example, a `Router` configured
with only `InstanceDev` refuses actions for `mycarrier-frontend-prod`.

### Actions

Only these four actions are accepted, and only on `argoproj.io` Rollouts (`Group` `argoproj.io`,
`Kind` `Rollout`). Any other action or resource kind, such as `restart` on a Deployment, and an
empty application name, are refused with an error before any HTTP call.

| Constant | Action | Effect | Repeat-safe |
|----------|--------|--------|-------------|
| `ActionAbort` | `abort` | Sets `status.abort` on the Rollout | Yes |
| `ActionPromoteFull` | `promote-full` | Skips the remaining canary steps | Yes |
| `ActionRetry` | `retry` | Clears an abort so the Rollout tries again | Yes |
| `ActionResume` | `resume` | Clears the pause conditions | No |

Repeat-safe means a repeat never changes the Rollout, not that it always succeeds. `abort` is not offered once the Rollout is aborted or fully promoted; both cases return `ErrConflict`, so re-read `RolloutStatus.Aborted` to tell them apart. `retry` is not offered once the abort is cleared. `promote-full` is not offered once the Rollout is fully promoted; while a promotion is still in progress a repeat is posted again, harmlessly.

`resume` is not idempotent: a repeated resume can release the next `pause: {}` step.

### Request flow

1. An empty `appName`, `ref.Name` or `ref.Version`, a `ref` that is not an `argoproj.io`
   `Rollout`, or an action other than the four above returns an error (not wrapping
   `ErrConflict`) without any HTTP call.
2. The action is checked against ArgoCD's action discovery
   (`GET /api/v1/applications/{name}/resource/actions`). ArgoCD does not enforce an
   action's `disabled` flag when running it, so an action that is absent or disabled
   returns an error wrapping `ErrConflict` and nothing is posted.
3. The action is sent with `POST /api/v1/applications/{name}/resource/actions/v2`. The
   POST is a single attempt and is never retried. A non-2xx answer is returned as
   `*APIError`.

### Required ArgoCD RBAC

The token of each instance needs these policies on the Application:

```
p, <role>, applications, get, <project>/<app>, allow
p, <role>, applications, action/argoproj.io/Rollout/<action>, <project>/<app>, allow
```

where `<action>` is each of `abort`, `promote-full`, `retry` and `resume` that the
caller runs.

`ListApplications` lists only the Applications the token may `get`, so a scan of a whole
instance needs `p, <role>, applications, get, */*, allow`; it is the same policy that
`ListRollouts` needs on each Application it reads.
`*/*` also matches `<project>/<namespace>/<app>`, so the policy covers Applications
outside the control-plane namespace too; `ListRollouts`, `GetLiveResource` and `Router`
still read only Applications in the control-plane namespace, and a caller skips any
other one.

## Context Support

The read methods `GetApplication`, `GetManifests` and `GetArgoApplicationResourceTree`
have context-aware variants suffixed with `WithContext`. `ListApplications`, `ListRollouts`, `ListRolloutGroup` and
`RunResourceAction` take `ctx` as their first parameter and have no no-ctx variant.
The ctx-aware variants honor `ctx` cancellation and deadline so callers can bound HTTP latency (including connect, TLS handshake, and read)
by their own timeouts — important when an upstream operation like
`WaitForSyncStart` advertises ctx-cancellation honoring and must not be
outlived by a hung TCP connection.

| Existing (no-ctx)                       | Context-aware variant (preferred in new code)          |
|----------------------------------------|--------------------------------------------------------|
| `GetApplication(name)`                 | `GetApplicationWithContext(ctx, name)`                 |
| `GetManifests(rev, name)`              | `GetManifestsWithContext(ctx, rev, name)`              |
| `GetArgoApplicationResourceTree(name)` | `GetArgoApplicationResourceTreeWithContext(ctx, name)` |

The no-ctx variants are retained for backward compatibility and delegate
internally to the ctx-aware variants with `context.Background()` — behavior
for existing callers is unchanged.

```go
ctx, cancel := context.WithTimeout(parentCtx, 30*time.Second)
defer cancel()

appData, err := client.GetApplicationWithContext(ctx, "my-application")
if err != nil {
    // errors.Is(err, context.DeadlineExceeded) // deadline hit
    // errors.Is(err, context.Canceled)         // parent cancelled
    log.Fatal(err)
}
```

Note on retry interaction: the underlying `retryablehttp.Client` uses
`DefaultRetryPolicy`, which does **not** retry requests that fail with
`context.Canceled` or `context.DeadlineExceeded`. A cancelled or expired ctx
short-circuits retries and returns promptly. Action calls take a `ctx` directly and
honor it the same way.

## Retry Strategy

All GET requests (application data, manifests, resource tree, rollout group reads and
action discovery) share one retry strategy:

- **Maximum Retries**: 3 retries, so 4 attempts in total
- **Backoff Strategy**: Exponential backoff with delays of 1s, 2s, 4s between attempts. When ArgoCD answers 429 or 503 with a `Retry-After` header, the retry client waits for that long instead, without capping it at the 4s maximum
- **Retry Conditions**: Network errors, HTTP 429, and HTTP 5xx server errors other than 501
- **No Retry Conditions**: Other HTTP 4xx client errors (authentication, authorization, etc.) and HTTP 501

Action POSTs are never retried: they are sent exactly once, because a repeated `resume`
can release the next `pause: {}` step.

## Error Handling

An HTTP answer with a status of 400 or above that is not retried is returned as
`*APIError`: any status on an action POST, and on GETs every 4xx except 429, plus 501.
A GET still answered with 429, or with a status of 500 or above other than 501, after its
retries returns the retry client's `giving up after N attempt(s)` error instead: an untyped
error with no body whose text does not name the status.

```go
type APIError struct {
    StatusCode int    // HTTP status code
    Body       string // raw response body, typically grpc-gateway JSON
}
```

`Error()` renders `client error <code>: <body>` for 4xx statuses and
`server error <code>: <body>` for 5xx statuses.

Sentinel errors match through `errors.Is`:

| Sentinel | Matches |
|----------|---------|
| `ErrPermissionDenied` | HTTP 403. ArgoCD answers 403, not 404, for an Application that does not exist (this client never sends a project), so a 403 can mean a missing permission, a missing Application, or ArgoCD failing to read the Application; that last one is an ArgoCD-side failure, usually transient, and is not retried |
| `ErrNotFound` | HTTP 404, and HTTP 400 whose body contains `not found as part of application` (a resource that is not in the Application) |
| `ErrConflict` | HTTP 409, or an action the resource does not currently offer (disabled or absent in ArgoCD's action discovery) |
| `ErrInstanceNotConfigured` | An application that routes to an instance without a configured server URL and token |

```go
_, err := client.GetApplicationWithContext(ctx, "my-application")
switch {
case errors.Is(err, argocdclient.ErrNotFound):
    // the Application was deleted while the request was in flight; one already
    // missing is reported as ErrPermissionDenied
case errors.Is(err, argocdclient.ErrPermissionDenied):
    // the token may not read it, the Application does not exist, or ArgoCD failed to read it
}

var apiErr *argocdclient.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode, apiErr.Body)
}
```

Other failures:

- **Network Errors**: Retried with exponential backoff for GET requests
- **Server Errors (5xx other than 501)**: Retried with exponential backoff for GET requests; returned immediately as `*APIError` for action POSTs
- **Too Many Requests (429)**: Retried with exponential backoff for GET requests
- **Client Errors (4xx other than 429)**: Returned immediately without retry
- **Parsing Errors**: Returned immediately without retry

## Examples

### Complete Example

```go
package main

import (
    "fmt"
    "log"
    "os"
    argo "github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient"
)

func main() {
    // Set environment variables (or use your preferred method)
    os.Setenv("ARGOCD_SERVER", "https://argocd.example.com")
    os.Setenv("ARGOCD_AUTHTOKEN", "your-bearer-token")

    // Load configuration
    config, err := argo.LoadConfig()
    if err != nil {
        log.Fatal("Config error:", err)
    }

    // Create a new client
    c := argo.NewClient(config)

    // Get application data
    fmt.Println("Fetching application data...")
    appData, err := c.GetApplication("my-app")
    if err != nil {
        log.Fatal("Application error:", err)
    }

    fmt.Printf("Application: %s\n", appData["metadata"].(map[string]interface{})["name"])

    // Get manifests
    fmt.Println("\nFetching manifests...")
    manifests, err := c.GetManifests("cbbb3fb9c683ae8b75bb182482a59", "my-app")
    if err != nil {
        log.Fatal("Manifests error:", err)
    }

    fmt.Printf("Retrieved %d manifests\n", len(manifests))
}
```

## Testing

Run the tests from the repository root:

```bash
make test PKG=argocdclient
```

Run the linter:

```bash
make lint PKG=argocdclient
```

Check the coverage threshold:

```bash
make check-coverage PKG=argocdclient
```

## License

This project is licensed under the terms specified in the repository's LICENSE file.
