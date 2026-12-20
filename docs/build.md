# Build choice for F03

Use native Go and a serial Make entry point at bootstrap. The root package
and the checker are independent modules. Each builds with the standard
library alone. The checker reads module files with Go's own parser and
inspects imports using the Go syntax tree, including files behind build tags.
The build has no second dependency graph or SDK build configuration to keep
synchronized.

## Measurement on 20 December 2026

The comparison used a temporary directory containing the same
`tools/check/policy.go`, `policy_test.go` and `go.mod` for both runs.
These two top-level tests and their ten subtests check the SDK import
boundary. All twelve events passed in each run. No skipped event was counted.

| Elapsed seconds | First | Second | Third |
|---|---:|---:|---:|
| Go 1.27.5 | 0.876 | 0.808 | 0.715 |
| Bazel 9.0.2 with rules_go 0.60.0 | 121.867 | 19.924 | 24.096 |

Linux amd64, one Go worker, CGO disabled, no workspace, shared VM.
Both tools retained existing caches. The Go toolchain was installed locally.
Bazel used a new project with a pinned Go SDK and a batch JVM capped at
1,400 MiB. The first call included toolchain preparation. These are elapsed
times for running one small check, including tool startup. They cannot
predict a full SDK build, an interactive Bazel server or remote caching.

## Reproduce the comparison

Copy the three files to a temporary directory. Set `GOMAXPROCS=1`,
`GOFLAGS=-p=1`, `GOWORK=off` and `CGO_ENABLED=0`. Use Go 1.27.5 on PATH.
Measure three serial runs of `go test -count=1 -p=1 -parallel=1 -v .` using
a monotonic clock. For Bazel use the following disposable inputs.

`MODULE.bazel`

```starlark
module(name = "framework_cost")
bazel_dep(name = "rules_go", version = "0.60.0")
go_sdk = use_extension("@rules_go//go:extensions.bzl", "go_sdk")
go_sdk.download(version = "1.27.5")
```

`BUILD.bazel`

```starlark
load("@rules_go//go:def.bzl", "go_test")
go_test(name = "policy_test", srcs = ["policy.go", "policy_test.go"], pure = "on")
```

Pin Bazel 9.0.2 and measure three serial invocations of

```sh
bazel --batch --host_jvm_args=-XX:ActiveProcessorCount=1 --host_jvm_args=-Xmx1400m \
  test --jobs=1 --loading_phase_threads=1 --nocache_test_results --test_output=all \
  --test_arg=-test.v --test_arg=-test.parallel=1 //:policy_test
```

Revisit the decision when generated inputs, cross-platform builds or remote
cache reuse materially change the costs. Include representative provider
modules and the complete generation check in that comparison.
