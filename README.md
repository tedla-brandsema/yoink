<!-- Generated from .readme/YOINKME.md with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Yoink

Maintain shared content in one place and reuse it across documents.
Yoink assembles text from local files and URLs, either from the command
line or as a Go library.

[![Tests](https://github.com/tedla-brandsema/yoink/actions/workflows/test.yml/badge.svg)](https://github.com/tedla-brandsema/yoink/actions/workflows/test.yml)

## Introduction

When the same passage appears in several documents, updating one copy
can leave the others out of date.
With Yoink, each document points to the source. Edit the original once
and rebuild the documents to update every inclusion.

Each document controls how much it uses and where the text goes.
A `.yoink` line can bring in an entire file, a range of lines or a
passage between two markers. A shared section can include other
sections. Go applications can also register commands that compute text.

[Explore Yoink](docs/index.md) or try a small example below.

### Prerequisites

To try the example, [open a terminal in a new folder](docs/installation.md#open-a-terminal).
If `yoink -h` prints `Usage:`, use the **Installed** command below.
Otherwise, [download Yoink](docs/installation.md#choose-a-download)
and use the download command for your system. You also need a text editor.

## Try it

Suppose you need four lines of a poem for a reading sheet. Keeping a
second copy of those lines gives you two places to correct a typo.
Instead, tell Yoink where to find the passage.

Save [quatrains.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/quatrains.txt) and
[excerpt.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/excerpt.txt) in your working folder.
Right-click each link and choose **Save Link As**. Run `ls` to check
that both filenames appear. Open `excerpt.txt` in your editor.

```text
From Sonnet 18

.yoink quatrains.txt 6,9
```

The title stays in the reading sheet. The last line asks Yoink to insert
lines 6 through 9 of `quatrains.txt`. Run the command for your setup.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink excerpt.txt` |
| Windows PowerShell download | `.\yoink.exe excerpt.txt` |
| Installed | `yoink excerpt.txt` |

The terminal shows the reading sheet. Neither input file changes.

```text
From Sonnet 18

Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;
```

Change `6,9` to `1,4` in `excerpt.txt`, save it and repeat the command.
The same title now heads the first stanza. If the source might gain lines
at the top, [select by markers](docs/cookbook.md#rearrange-lines-without-changing-the-source)
so the selection follows the text.

## Use Yoink in your own project

- [Generate a README from a working example](docs/learn.md) and check for
  stale code snippets in a build.
- [Write the result to a file](docs/cookbook.md#write-a-composed-document)
  when you need a document to share.
- [Compose a document in Go](docs/cookbook.md#compose-a-file-in-go) when
  you need the result in your application. The example creates a module,
  installs the dependency and runs a complete program.

## Documentation

[Overview](docs/index.md) · [Quickstart](docs/learn.md) · [Architecture](docs/architecture.md) · [Cookbook](docs/cookbook.md) · [API reference](docs/reference.md) · [Installation](docs/installation.md)

Use trusted inputs. An included document can name other files and HTTP endpoints.
Review [resource boundaries](docs/reference.md#composition-and-resource-boundaries)
before enabling recursion.

## Maintaining the guides

The [Quickstart](docs/learn.md) uses [the README example](examples/readme/).
After changing that example, run
`go run ./cmd/yoink -o examples/readme/README.md examples/readme/README.tmpl`
from the repository root.
The [nested include recipe](docs/cookbook.md#build-release-notes-with-nested-includes) uses
the [report files](testdata/guide/) and [Go program](examples/compose/).
The cookbook uses the [sonnet files](examples/sonnet/) and
[custom commands](examples/commands/). The longer walkthrough uses
[recursive documents](testdata/recursive/). Keep diagrams in `docs/assets/`.

Edit the [templates](.readme/) for the README, Quickstart and cookbook.
Use Go 1.24.4 or newer from the repository root.
Run `go test ./docs -run TestPublishedPages -update`, review the diff,
then run `go test -race ./...`. The tests assemble each reader's files
in a temporary directory. Edit the other pages directly. When inputs
change, update the pinned GitHub links in the guides and tests once the
new files are public.

Yoink grew out of the [Go Present tool](https://pkg.go.dev/golang.org/x/tools/present).
See the [changelog](CHANGELOG.md), [MIT license](LICENSE) and [third-party notice](NOTICE).
