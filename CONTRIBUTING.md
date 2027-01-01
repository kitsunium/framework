# Contributing to Kitsunium Framework

Use a focused branch and a pull request against `develop`. Its checks start when
it is marked ready. `main` moves only by a promotion, which runs them again
([kodflow/post-commit](https://github.com/kodflow/post-commit/blob/main/flow/README.md)).

Link the migration
ticket, describe any intentional API break and its replacement, and record
the tested revisions, commands, limitations and rollback. Preserve [source
provenance](docs/provenance.md), notices and the tests that motivated each
decision. Changes to a generator start with its source or design input.

## Local checks

Use Go 1.27.5, Bash, Make and Git on Linux. Use an executable temporary
directory for Go and the checker. Run from the repository root. Start with
a clean checkout or stage the reviewed input changes before verifying
generation. Review the diff again after running the checks.

| Command | Scope |
|---|---|
| `make build` | Compile every module without writing executables into the checkout. |
| `make test` | Run fresh tests in series and check their individual JSON events. |
| `make lint` | Check module metadata, formatting, dependency integrity and Go vet. |
| `make generate` | Derive the inventory from the module files and run each module's generators. |
| `make verify` | Run lint, build and tests, regenerate and fail on any unstaged diff or new file. |

All commands inspect the source tree, including Go files behind inactive build
tags. Tests that need a separate system belong in an explicit integration job.
A missing service or skipped test cannot qualify a feature. A successful build
without a named test does not qualify a package. The dependency test in
`app` runs the Go tool on the real public package and checks its transitive
imports before any application code is added.

## Module boundaries

- `app` is the public composition boundary. Keep optional engines out of its
  dependency graph. Only import SDK primitives under `github.com/kitsunium/sdk/pkg/v1`
  and exclude the legacy `app` family. An SDK implementation may have its own
  private transitive dependencies.
- Isolate third-party dependencies in a nested module such as
  `providers/<name>` or `connectors/<name>`. Give it a matching module path,
  its own notice, tests and dependency sums. The root must remain independent
  of all such providers.
- Modules under `tools`, `tests`, `examples` and `e2e` are auxiliary. The
  checker uses its own module. A qualification product with a different
  namespace lives in a separate temporary directory outside this tree.
- Add a module by creating its own `go.mod` and then running `make generate`.
  [design/modules.tsv](design/modules.tsv) is derived. Never edit it manually.
  Include only production rows in a release plan. Every production module
  needs a license. The check rejects local workspace files, replacements,
  symlinks, vendored code and common credential or binary file names. Review
  the actual archive and its contents before a release.

The bootstrap has no downloaded Go dependencies. CI uses `GOWORK=off`,
`GOTOOLCHAIN=local` and `GOPROXY=off`. When the first SDK dependency lands,
use the verified S09 module proxy in CI with a clean module cache. Require
exact versions, validate checksums, and verify the resulting graph and
candidate from a separate consumer as specified in the [qualification
matrix](docs/qualification.md). A neighboring SDK checkout is never required.
Version publication remains a separate authorized operation.
