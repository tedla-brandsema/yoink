<!-- Generated from .readme/YOINKME.md with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Yoink

Compose a document from local files, URLs or selected passages. Yoink replaces
command lines in place, preserving document order even when reads finish out of
order. Use the CLI for file inclusion or embed the Go library to
[register your own commands](docs/cookbook.md#add-a-command). It works on lines, so you control the validity of the resulting markup.

[![Tests](https://github.com/tedla-brandsema/yoink/actions/workflows/test.yml/badge.svg)](https://github.com/tedla-brandsema/yoink/actions/workflows/test.yml)

## Try it

With Go 1.24.4 or newer, run this from the checkout root.

```sh
go run ./cmd/yoink -depth 2 testdata/guide/report.txt
```

```text
Release notes
Changes
Faster imports.
Ready to ship.
```

Remove `-depth 2` and the inner command stays in the output.
[Follow both runs](docs/learn.md) to see why.

## Install

For the CLI, run `go install github.com/tedla-brandsema/yoink/cmd/yoink@v0.2.0`.
For a Go application, run `go get github.com/tedla-brandsema/yoink@v0.2.0` in your module.

To build from a checkout, run `go build -o ./yoink ./cmd/yoink` and
try `./yoink -depth 2 testdata/guide/report.txt`. Put the executable in a
directory on your `PATH` to run it outside the checkout.

## Documentation

[Overview](docs/index.md) · [Learn](docs/learn.md) · [Reference](docs/reference.md) · [Cookbook](docs/cookbook.md) · [Architecture](docs/architecture.md)

Use trusted inputs. An included document can name other files and HTTP endpoints.
Review [resource boundaries](docs/reference.md#composition-and-resource-boundaries)
before enabling recursion.

## Maintaining the guides

Edit the README, lesson and cookbook templates in [.readme](.readme/) and the source
[fixtures](testdata/guide/). Run `go test ./docs -run TestPublishedPages -update`
to refresh the three generated pages, review the diff, then run `go test -race ./...`.
The remaining documentation pages are hand-authored.

Yoink grew out of the [Go Present tool](https://pkg.go.dev/golang.org/x/tools/present).
See the [changelog](CHANGELOG.md), [MIT license](LICENSE) and [third-party notice](NOTICE).
