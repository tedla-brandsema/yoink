# Yoink overview

Yoink lets you maintain shared content in one place and reuse it across
multiple documents. It works with text from local files and URLs and
is available as a command-line tool and a Go library.

## Introduction

When several documents share the same content, a single correction
can mean tracking down every copy. Miss one and the documents disagree.
The more places you reuse the material, the harder it becomes to know
which version to trust.

With Yoink, the content stays where you maintain it. Each document
refers to the original and specifies how much to include. One can use
an entire file while another quotes a few lines. Each keeps its own
structure, formatting and explanation around the shared text.

You make the correction once. Yoink reads the source each time it
generates a document. Include that step in your build and every
document you rebuild picks up the correction.

The way you organize the source material can also differ from the way
you present it. Authors can maintain sections independently and combine
them in different orders for different audiences.

## Where to go next

- **[Quickstart](learn.md)**. Try Yoink by generating a README from a
  runnable example. Change the code and see how the snippet stays in sync.
- **[Architecture](architecture.md)**. See how Yoink finds its inputs,
  reads them concurrently and preserves their order.
- **[Cookbook](cookbook.md)**. See how to [update two documents with one edit](cookbook.md#update-two-documents-with-one-edit),
  follow nested includes or add your own command.
- **[API reference](reference.md)**. Look up command-line flags, selection
  syntax, Go functions, errors and resource limits.
- **[Installation](installation.md)**. Get the executable for your system
  or [use the library in a Go application](cookbook.md#compose-a-file-in-go).

[Go package documentation](https://pkg.go.dev/github.com/tedla-brandsema/yoink@v0.2.0) · [Release history](../CHANGELOG.md)
