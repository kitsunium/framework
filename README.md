# Kitsunium Framework

Kitsunium Framework assembles Go applications from explicitly selected providers.
Applications choose their transports, codecs and services per instance. The
[SDK](https://github.com/kitsunium/sdk) owns standalone primitives.

The project is at the [start of the migration](https://github.com/kitsunium/framework/issues/1).
The contracts below describe the target. No server API has been released.

## Design and verification

- [ADR 0001 · Composition and dependency direction](docs/adr/0001-composition.md)
- [External qualification, failure scenarios and rollback](docs/qualification.md)
- [Source provenance and licensing](docs/provenance.md)

Go 1.27.5 is the baseline shared with the SDK. No adjacent checkout is required.

## Check a clean checkout

Run `make verify` with Go 1.27.5, Make, Bash and Git. It checks all discovered
modules sequentially and fails on a skipped or empty test run. The bootstrap
uses the standard library and runs offline with `GOPROXY=off`.

- [Contribution and verification guide](CONTRIBUTING.md)
- [Production and auxiliary modules](design/modules.tsv)
- [Build comparison and decision](docs/build.md)
