[![CI Status](https://github.com/MyCarrier-DevOps/goLibMyCarrier/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/MyCarrier-DevOps/goLibMyCarrier/actions/workflows/ci.yml)
# goLibMyCarrier

`goLibMyCarrier` is a Go library that provides utilities for authentication, configuration management, interaction with ClickHouse and OpenTelemetry integration. It is designed to streamline the development of Go applications by providing essential components for these common tasks.

## Overview

`goLibMyCarrier` includes the following components:

-   **`argocdclient`**: Provides a client to fetch ArgoCD application and manifest data with retry logic and error handling.
-   **`auth`**: Provides authentication middleware for Gin framework.
-   **`cievents`**: Constructs the CloudEvents (`git.push`, `unit.tester`, `scan.secrets`) that drive MyCarrier's CI pipeline. Compose-only — no transport — so both pushhookparser and pipeline-api can share the canonical payload shape.
-   **`clickhouse`**: Provides utilities to connect and query ClickHouse database.
-   **`github`**: Provides utilities to authenticate and interact with Github.
-   **`kafka`**: Provides utilities to produce and consume messages from Kafka.
-   **`logger`**: Provides a pre-configured logger using `go.uber.org/zap`.
-   **`otel`**: Integrates with OpenTelemetry for distributed tracing and logging.
-   **`vault`**: Provides utilities to interact with HashiCorp Vault.
-   **`yaml`**: Provides utilities to read and write yaml files.

## Installation

To install `goLibMyCarrier`, use the following Go command:

```bash
go get -u github.com/MyCarrier-DevOps/goLibMyCarrier/<module>@<version>
```

### Example

```bash
go get -u github.com/MyCarrier-DevOps/goLibMyCarrier/kafka@v1.3.6
```

## Go Pkg + Reports

| Package | Go Reference | Go Report Card |
|---------|--------------|----------------|
| `argocdclient` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/argocdclient) |
| `auth` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/auth.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/auth) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/auth)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/auth) |
| `cievents` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/cievents.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/cievents) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/cievents)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/cievents) |
| `clickhouse` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/clickhouse.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/clickhouse) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/clickhouse)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/clickhouse) |
| `github` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/github.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/github) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/github)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/github) |
| `kafka` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/kafka.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/kafka) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/kafka)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/kafka) |
| `logger` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/logger.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/logger) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/logger)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/logger) |
| `otel` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/otel.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/otel) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/otel)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/otel) |
| `vault` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/vault.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/vault) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/vault)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/vault) |
| `workflowmark` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/workflowmark.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/workflowmark) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/workflowmark)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/workflowmark) |
| `yaml` | [![Go Reference](https://pkg.go.dev/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/yaml.svg)](https://pkg.go.dev/github.com/MyCarrier-DevOps/goLibMyCarrier/yaml) | [![Go Report Card](https://goreportcard.com/badge/github.com/MyCarrier-DevOps/goLibMyCarrier/yaml)](https://goreportcard.com/report/github.com/MyCarrier-DevOps/goLibMyCarrier/yaml) |

## Development

### Running Tests

Run the full test suite (all modules) with the race detector enabled:

```bash
make test
```

Run tests for a single module:

```bash
make test PKG=github
```

Run tests manually with the race detector for a single module:

```bash
cd github && go test -race -count=1 -timeout 120s ./...
```

The `-race` flag instruments the binary to detect concurrent memory access violations at runtime. It adds ~2–10× CPU overhead but catches data races that would otherwise produce non-deterministic bugs. **Always run with `-race` locally before opening a PR.**

### Other Make Targets

| Target | Description |
|--------|-------------|
| `make lint` | Run `golangci-lint` across all modules |
| `make fmt` | Format all modules |
| `make tidy` | Run `go mod tidy` across all modules |
| `make check-sec` | Scan for known vulnerabilities |
| `make test PKG=<module>` | Test a single module |
| `make lint PKG=<module>` | Lint a single module |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for the review rules, the local checks and how to open a
pull request, and [RELEASING.md](RELEASING.md) for how a merge becomes a release of every
module.

## Versioning

This library follows [Semantic Versioning](https://semver.org/).

## Breaking changes

Each break below is a **minor** release, not a patch. Every module releases at one shared
version, so the sibling modules get the minor too. [RELEASING.md](RELEASING.md) ("The
version") says how to make one: `+semver: minor` in the squash commit message, or a
one-release `next-version` floor in `.github/Gitversion.yml`.

### `slippy`, `postgres` and `postgresmigrator` moved to slippy-api — since `v1.9.0` (DEVOPS-791)

The three modules are gone from this repository. Their code lives in
[slippy-api](https://github.com/MyCarrier-DevOps/slippy-api), in the one module `slippy/`, and
changes there need no release here. The tags that exist stay, so a build that pins one keeps
working, but it gets no more updates. `slippyapi`, the URL helper, stays in this repository.

| Old import | New import |
|---|---|
| `goLibMyCarrier/slippy` | `slippy-api/slippy` |
| `goLibMyCarrier/postgres` | `slippy-api/slippy/postgres` |
| `goLibMyCarrier/postgresmigrator` | `slippy-api/slippy/postgresmigrator` |

A service that only reads or writes slips calls slippy-api with
`github.com/MyCarrier-DevOps/slippy-api/slippy-client` instead of the library. The sections on
`slippy` below describe older releases; the files they name are in slippy-api now.

### `repocanon` and `argocdclient`: the `production-csp-*` prod names are retired — since `v1.8.0`

DEVOPS-589 finished on 2026-12-06, and no `production-csp-*` Application is left. This release
drops the fallback that `v1.5.17` and `v1.7.0` kept. Consumers bump, delete their two-name code
and update their tests. Bump `argocdclient` and `repocanon` together to the same version in one `go get`: a mixed pair (new `argocdclient`, old `repocanon`) routes the old first candidate `production-csp-prod-<svc>` to the DEV instance.

| What changed, for `prod` only | Before | Since `v1.8.0` | Migration |
|---|---|---|---|
| `Names.ArgoCDAppName("prod", <chart not mc-environment>)` | `production-csp-prod-<svc>` | `production-prod-<svc>` | Update the expected strings. |
| `Names.ArgoCDAppNameCandidates`, same input | `[production-csp-prod-<svc>, production-prod-<svc>]` | `[production-prod-<svc>]` | Delete the "both present is ambiguous" logic. |
| `repocanon.ClusterFor("prod")` | `production-csp` | `production` | Update the expected strings. |
| `repocanon.ClusterCandidates("prod")` | `[production-csp, production]` | `[production]` | Delete the second-candidate fallback. |
| `Names.ArgoCDAppNames`, level-1 name for prod | `production-csp-prod-<stack>` | `production-prod-<stack>` | Update the expected strings. |
| `repocanon.LegacyProdCluster` | exported constant | removed | None: no importer was found in MyCarrier-DevOps or MyCarrier-Engineering. |
| `argocdclient.RouteInstance` for `production-csp-*` names | `InstanceMgmt` | falls through: `InstanceDev`, or `InstanceProd` when the name ends in `-prod` | No change to how consumers call `RouteInstance`: they pass `production-prod-*` names. Consumer tests that pin a `production-csp-*` name to the MGMT instance must drop or change those rows when you bump: the names now route to DEV, or to PROD with a `-prod` suffix. |

### `repocanon` and `argocdclient`: the `development-lab-*` names are retired — since `v1.7.0`

The labs cutover finished on 2026-12-02: the lab apps now run only as `labs-<env>-<svc>`, and no
`development-lab-*` Application is left. This release drops the old names that `v1.6.0` kept as
a fallback.

| What changed, for `lab-dev` and `lab-preprod` only | `v1.6.x` | Since `v1.7.0` | Migration |
|---|---|---|---|
| `Names.ArgoCDAppNameCandidates`, chart not `mc-environment` | `[labs-<env>-<svc>, development-<env>-<svc>]` | `[labs-<env>-<svc>]` | None after the cutover. A caller that still finds a `development-lab-*` app is looking at a leftover. |
| `argocdclient.RouteInstance` for `development-lab-dev-*` and `development-lab-preprod-*` | `InstanceMgmt` | `InstanceDev`, the default | None: no app has these names. |

### `repocanon` and `argocdclient`: the lab environments move to the labs cluster — since `v1.6.0`

The two lab environments, `lab-dev` and `lab-preprod`, move from the development cluster to a
cluster of their own, `labs`, with their apps in GitOps-labs. For those two environments only,
`repocanon` now gives the labs cluster's names and buckets. Every other environment is unchanged.

The API is unchanged. What breaks is the timing. Until the labs cutover, the lab apps exist only
under their old `development-lab-*` names on the `development` cluster. Before the cutover, a
consumer would look for Applications, GitOps paths and a cluster that don't exist yet if, for a
lab environment, it resolves a lab app by one name with no fallback, or uses any of these:
- `MetaEnvFor`;
- `ClusterFor`;
- `ClusterCandidates`;
- the L1 name from `ArgoCDAppNames`.

**Don't bump deploy-reporter, gitops-rollback or MC.TestEngine DeployVerifier to `v1.6.0` or
later before the labs cutover.** The cutover bumps them, together with their own lab changes, in
step C of ManagementInfra `docs/superpowers/plans/2026-11-30-labs-cluster-rollout.md`. Until then,
the first candidate each one tries for a lab app is a name that doesn't exist yet. Every module
releases at the shared version, so this also applies to a bump made for any other reason.

These consumers can bump any time:
- pipeline-api, which calls only `ArgoCDAppNameCandidates` and probes the list;
- canary-coordinator, which calls `RouteInstance` and `ClusterCandidates("prod")`; neither changes
  for the names it uses;
- autotriggertests, Slippy and MC.TestEngine Worker, which use `FromRaw` only.

| What changed, for `lab-dev` and `lab-preprod` only | Before | Since `v1.6.0` | Migration |
|---|---|---|---|
| `Names.ArgoCDAppName`, chart not `mc-environment` | `development-<env>-<svc>` | `labs-<env>-<svc>` | Bump at the cutover. A caller that must work before and after it uses `ArgoCDAppNameCandidates`. |
| `Names.ArgoCDAppNameCandidates`, chart not `mc-environment` | `[development-<env>-<svc>]` | `[labs-<env>-<svc>, development-<env>-<svc>]` | None. Probe in order, as for prod. `v1.7.0` drops the old name. |
| `MetaEnvFor` | `dev` | The environment itself (`lab-dev`, `lab-preprod`), matching GitOps-labs' `Apps/<env>-<appstack>` | Bump at the cutover. |
| `ClusterFor` | `development` | `labs` (new constant `LabsCluster`) | Bump at the cutover, when the `labs` cluster is registered with Argo CD. |
| `Names.ArgoCDAppNames` L1, every chart including `mc-environment` | `development-dev-<appStack>` | `labs-<env>-<appStack>` | Bump at the cutover. L2 is unchanged. |
| `ClusterCandidates(MetaEnvFor(<lab env>))` | `[development]` | `[labs]`, with no fallback, unlike the prod rename | Bump at the cutover. |
| `argocdclient.RouteInstance` for `labs-lab-dev-*` and `labs-lab-preprod-*` | `InstanceDev`, the default; no app had these names | `InstanceMgmt` | None. |

An `mc-environment` chart on a lab environment keeps `<svc>-<env>`; the pipeline refuses that
combination.

### `slippy`: the ClickHouse slip store is removed — since `v1.5.0` (DEVOPS-343)

Postgres has been the only operational slip store since DEVOPS-127. The ClickHouse store, its
schema API and the constructor that built it are gone, and the `slippy` module no longer
requires `goLibMyCarrier/clickhouse`, `clickhousemigrator` or `clickhouse-go` (both modules
stay in this repo). Full list in `slippy/CLAUDE.md`'s Breaking changes section.

`slippy` v1.5.0 requires `github` v1.5.0, so a consumer that bumps only `slippy` also gets the
`github` release whose `NewGraphQLClient` never puts the configured private key in an error.

In every `github` tag from v1.3.41 below v1.5.0, prereleases included, `NewGraphQLClient`, which `slippy`'s
`NewGitHubClient` calls, reads a key value not starting with `-` as a file path, and its error echoes the whole value:
`failed to read private key file: open <value>: …`. That covers a PEM behind a leading line break, space, BOM or quote,
and a base64 value. If any log captured such an error, deploy a new key for that GitHub App wherever the logged key is
configured, then delete it under the App's Private keys, matched by SHA-256 fingerprint, since App keys never expire.

| What changed | Migration |
|---|---|
| `NewClient(Config)` — **removed** | Build the store and inject it: `store, err := slippy.NewPostgresStore(pool, pipelineConfig, logger)` (check `err`), then `slippy.NewClientWithDependencies(store, githubClient, config)`. |
| `ClickHouseStore`, `RunMigrations`, `GetCurrentSchemaVersion` and the rest of the ClickHouse schema API — **removed** | Use `PostgresStore` and `RunPostgresMigrations`. A consumer that still reads the frozen ClickHouse slip schema version calls `m, err := clickhousemigrator.NewMigrator(conn, nil, clickhousemigrator.WithDatabase(db), clickhousemigrator.WithTablePrefix("slippy"))` (check `err`), then `m.GetSchemaVersion(ctx)` itself. |
| `Config.ClickHouseConfig`, `Config.Database`, `Config.SkipMigrations`, `Config.WithDatabase`, `Config.Validate`, `Config.ValidateMinimal` — **removed** | Delete the references. `Validate`'s non-ClickHouse checks split two ways. The caller's: `PipelineConfig` is non-nil (`ConfigFromEnv` leaves it nil when `SLIPPY_PIPELINE_CONFIG` fails to load; `LoadPipelineConfig` returns why), and the GitHub app ID and private key are set. `NewClientWithDependencies` corrects the rest instead of rejecting them: a `HoldTimeout`, `PollInterval` or `AncestryDepth` of 0 or less gets `DefaultConfig`'s value, and `AncestryMaxDepth` is raised to at least `AncestryDepth`. It never gets `DefaultConfig`'s 100, so a Config that leaves it unset never widens the ancestry search past `AncestryDepth`. `DefaultConfig().Database` was `"ci_test"` in `-test`/`-dev`/`feature*`/`dev` namespaces and `"ci"` otherwise; a consumer that needs that name computes it. |
| `Slip.Sign`, `Slip.Version` — **deprecated**, always zero | Stop reading them. |

`ErrRepaveUnsupported`, `ErrResetUnsupported` and `ErrClaimUnsupported` are unchanged.

### `slippy`: the claim joins `SlipStore` — since `v1.4.0` (DEVOPS-367)

This is the break the `v1.4.0` floor existed for, and it is the one a consumer meets
first: `slippy.SlipStore` gained three methods, so any out-of-repo implementation (a
`var _ slippy.SlipStore = (*fakeStore)(nil)` assertion, a hand-rolled test double) fails to
compile until all three exist. Full contracts are on the interface in `slippy/interfaces.go`
and the model is in `.github/STATE_MACHINE_V3.md`; the migrations are covered by
`slippy/CLAUDE.md`'s rollout-order section.

| What changed | Migration |
|---|---|
| `ClaimSlip(ctx, correlationID string, expected []SlipStatus, claimedBy, reason string) (ClaimOutcome, error)` — **new on `SlipStore`**, and it returns an outcome rather than a bare error | Implement it. Route the decision through `slippy.DecideClaim` so it cannot drift from the store; a store that cannot claim returns `ErrClaimUnsupported` (wrapped). `ClaimOutcome{Claimed, Prior, InFlight}`: `Claimed=false` is the idempotent repeat with nothing written, not a failure, and a caller that must not dispatch onto running work branches on `InFlight`. |
| `ReleaseClaim(ctx, correlationID, releasedBy, reason string) (ReleaseOutcome, error)` — **new on `SlipStore`**, also an outcome | Implement it via `slippy.DecideRelease`. `ReleaseOutcome{Released, Status}`: `Released=false` means work is in flight and the claim was KEPT with nothing written — the arm all but the last of a run's N post-job releases take. |
| `ProbeSchema(ctx) error` — **new on `SlipStore`** | Implement it. A store with no schema of its own returns `nil`. Consumers reach it through `Client.ProbeSchema` and treat `ErrSchemaBehind` as "not ready". |
| `ErrRunInFlight` — **removed** | Delete the `errors.Is(err, slippy.ErrRunInFlight)` branch and read `ReleaseOutcome.Released` instead. Work in flight stopped being an error because it is the normal outcome, not a failure. |
| `ReleaseMarker(status SlipStatus, releasedBy, reason string)` — **signature changed** | Drop the old `restored` argument at the call site. A release never restores anything; the status it records is the slip's status at release time. |
| `DecideClaim(status, claimedFrom SlipStatus, inFlight bool, expected []SlipStatus)` — **signature changed** within `v1.4.0` | Pass `slippy.RunInFlight(slip)` read from the same locked row, and put that same value in `ClaimOutcome.InFlight`. The live-run refusal reads that evidence rather than the status name, so a `pending` slip with a step running is refused and an `in_progress` slip with nothing running is claimable. |

`slippytest.MockStore.CommitIndex` was also removed in the same release (DEVOPS-231); see
`slippy/CLAUDE.md` for why deleting the line is usually — but not always — the whole fix.

### `postgresmigrator` / `clickhousemigrator`: `MigrationError.Unwrap()` returns `[]error` — since `v1.4.0` (DEVOPS-344)

`MigrationError.Unwrap()` now returns `[]error` instead of a single `error`: the
`ErrMigrationFailed` sentinel, plus `ErrMigrationRevertFailed` for a down in **either**
migrator, then the underlying cause. `errors.Is` and `errors.As` see all of them, so sentinel
checks and `errors.As(err, &pgErr)` keep working — and `errors.Is(err, ErrMigrationFailed)`
starts working, which is the point of the change.

What breaks: `errors.Unwrap` only calls the single-error `Unwrap() error` form, so
`errors.Unwrap(err)` and a direct `migErr.Unwrap()` no longer hand back the cause. Use
`migErr.Cause()` for that.

## Support

For issues, questions, or contributions, please visit the [GitHub repository](https://github.com/MyCarrier-DevOps/goLibMyCarrier).
