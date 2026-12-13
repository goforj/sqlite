# Maintaining the driver

## Build and runtime measurements

Before tagging a release, require both Go versions to pass on every target and check correctness and performance on the proposed revision. The strongest reason to adopt it is repeated compilation of SQLite on clean builders. Developers who already have a warm Go build cache should expect little difference.

## v1.0.0 results

The [Linux amd64 release benchmark](https://github.com/goforj/sqlite/actions/runs/49071587325/job/150948662500) measured engine compilation at 5.884 s for the stock driver and 2.933 s for GoForj over five alternating pairs.

For the app comparison we built the same GoForj v0.48.1 CLI and web API app on an Apple M4 Max with Go 1.27.0 and cgo disabled. Only the SQLite import and driver dependencies changed. The stock app used glebarez/sqlite v1.11.0. Both used modernc.org/sqlite v1.63.0 as the engine source.

| App compile and link | Stock | GoForj v1.0.0 | Pairs |
| --- | ---: | ---: | ---: |
| SQLite and its dependents uncached | 4.729 s | 3.109 s | 7 |
| Warm packages, fresh link | 0.920 s | 0.910 s | 8 |

We alternated build order and removed the output before each build. Each uncached build started with a copy of the same cache of unrelated dependencies. Timings exclude downloads and code generation. An earlier five-pair run during other test activity measured 7.258 s and 4.363 s respectively. The README reports the quieter run.

## Pre-release comparison

The chart in the README uses this earlier rehearsal on an Apple M4 Max with Go 1.27.0, cgo disabled and unrelated dependencies warm.

| Workload | Stock | Generated | Samples per driver |
| --- | ---: | ---: | ---: |
| SQLite engine compilation | 1.846 s | 0.366 s | 5 |
| Driver build including package loading | 1.958 s | 0.445 s | 5 |
| Fresh GoForj CLI and web API app, compile and link | 5.012 s | 3.132 s | 5 |
| Same app with warm package cache and a fresh link | 0.990 s | 0.943 s | 8 |

The app measurements used `go build -o bin/rehearsal ./cmd/app` with the output removed before each build. They exclude code generation and dependency downloads. The host ran other processes during the trial. The warm difference is small enough to treat as noise. Machines with fewer cores may see smaller gains.

Run `make performance` on an idle machine. Use `make benchmark` for measurements without pass or fail thresholds. The compile harness alternates drivers, copies an external-dependency cache before each build, and checks the Go action graph for accidental cache hits or unexpected builds. The runtime harness runs identical benchmarks in separate processes. Investigate repeatable increases in latency or allocation counts before adopting an update.

The performance check uses five build pairs and twenty runtime pairs per workload. Each round covers every query and alternates which driver runs first. The following thresholds are release safeguards. They are relative to the stock driver on the same machine.

- Both engine compilation and end-to-end driver build time must improve by at least 25% at the median.
- Each runtime workload must keep the same or a lower median allocation count.
- For both elapsed time and process CPU time, a workload fails if its median paired slowdown exceeds 5% or if at least 18 of 20 pairs slow down by more than 2%.

Investigate missing samples and failures on an idle host. Do not drop individual slow runs. These checks can detect regressions in the measured workloads. They cannot guarantee performance for every query or CPU.

## How the build works

The generator parses and type-checks upstream Go source for each target. It partitions declarations into a shared package, an initializer and twelve function packages. The driver imports the packages it calls directly. Cyclic references between partitions use private `//go:linkname` directives. The generator also rewrites integer conversions, local scratch storage and callback references. These transformations depend on the source shape of the pinned release.

The generated engine occupies about 37 MiB of source across six targets. Darwin arm64 alone uses 3,968 linker directives. They bind symbols within this generation. Changes to the Go compiler or upstream code can still invalidate assumptions about type layout, pointer lifetimes or initialization. Keep the ordinary Go compiler settings and rerun the verification suite on each supported Go release.

## Check upstream changes

The weekly [source check](.github/workflows/upstream.yml) runs `python3 tools/upstream.py`. It fails when a new driver or GORM release appears or the latest modernc release changes files under `lib/`. A modernc release that changes only its own driver leaves our engine unchanged. Review the upstream changes before updating the pins and regenerating.

## Reproduce the package

Use a Unix shell, Make, Python 3.11 or later and Go. The release workflow uses Go 1.27.0. The root module and the nested generator module each have a go.mod and go.sum.

| Input | Pinned version | Where to review |
| --- | --- | --- |
| modernc.org/sqlite | v1.63.0 | Both modules, tools/generate/build.py and tools/generate/feather/main.go |
| modernc.org/libc | v1.80.1 | Both modules and tools/generate/build.py |
| github.com/glebarez/go-sqlite | v1.23.0 | tools/generate/go.mod and tools/generate/build.py |
| github.com/glebarez/sqlite | v1.11.0 | tools/gorm.py |

1. Review upstream changes and licenses. Update the relevant module versions and verified sums together. Use `go mod download -json module@version` to inspect the selected version and sum. Review the AST transformations before accepting a changed engine. A newer fallback dependency alone leaves the optimized engine unchanged.
2. Run `go mod tidy` in each module, then `make generate` at the root. The generator stages all targets in a temporary directory before updating files. Review stale files explicitly if a target or upstream file disappears. Never patch a generated file by hand.
3. Run `make check` to compare regenerated bytes with the checkout. Review the source diff, generated output and license changes together.
4. Run `make verify`. This checks both modules, the pinned engine and driver suites, SQL and GORM behavior, file handoff in both directions, cross-target linking and a local module proxy installation without replacements. The engine checks first verify the source stamps on untouched upstream files. The runtime tests then use the generated partitions under the upstream package namespace. The white-box upstream driver tests use a temporary copy of the matching low-level bindings and VFS. The upstream suite skips its internal multiprocess harness. The local suite starts four independent writers against one WAL database. It also compares query results against the stock driver using 16 deterministic datasets covering eight SQLite page sizes. Separate tests interrupt a query and reuse its connection, then check recovery after a process exits with uncommitted changes in WAL and rollback-journal modes.
5. Run `make performance` on the same machine as the baseline. Check native runtime results in CI before tagging. Cross-linking alone cannot verify runtime behavior. To execute both Linux test binaries locally, install Docker with support for both architectures, pull `busybox:1.37.0`, then run `RUN_LINUX=1 bash tools/platforms.sh`.

The vet wrapper accepts pointer conversions in generated driver files and pointer conversions, unreachable code and self-assignments in translated engine files. It passes through findings in handwritten code. Plain `go vet ./...` reports diagnostics from the translated sources.

## Rollout and rollback

Keep the framework generator on the stock driver until a module version is published and tested downstream. A GoForj rollout needs the import in `internal/generate/db.go`, the dependency catalogs and render fixtures, and an audit of direct database/sql callers such as backup. Editing a generated App connection file lasts only until the next build.

For rollback, stop database writers and close pools before restoring the prior driver and rebuilding. Retain a verified backup. The file handoff tests cover the pinned SQLite version and the features in the fixtures. Review any new SQL features or format requirements before rolling back across SQLite versions.
