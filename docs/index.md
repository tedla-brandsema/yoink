# Yoink overview

Keep a release note in one file and include it in several reports. A line
beginning with `.yoink` tells Yoink which file to read and, optionally,
which passage to insert. Everything around that line stays in place.

Start with the **CLI** for a build step or a **Go call** when the application
needs to set limits, cancel work or register commands. Both use the same
composition rules. Yoink treats markup as text. Validate the finished document
separately if your consumer needs valid HTML, JSON or another structured format.

| I want to… | Start here |
| --- | --- |
| See what changes when I follow another include | [Learn](learn.md) |
| Look up addresses, CLI flags, Go options and errors | [Reference](reference.md) |
| Extract a passage, reuse remote content or add a command | [Cookbook](cookbook.md) |
| Understand why concurrent work preserves document order | [Architecture](architecture.md) |

## Why line-based composition?

Yoink grew out of the Go Present tool. A build may need to assemble a config
file, a Markdown page or plain text without choosing an HTML renderer.
Yoink lets the parent document supply the surrounding syntax and lets
independent commands fetch their sources concurrently.

## Choose the stopping point

Use the default when you want to show an example containing a literal
command. Choose a finite depth when you know the document structure. Use
`-depth all` for a trusted tree of unknown depth, with [resource limits](reference.md#shared-resource-budgets)
and cycle detection. Review the [access implications](reference.md#composition-and-resource-boundaries)
before processing content supplied by others.

## Try a larger document

Once you have run the lesson, try the [multi-section fixture](../testdata/recursive/README.md).
It reuses the same source three times. Compare depth two with depth three to
see which of the three passages needs the extra level.

[Installation](../README.md#install) · [Go API](https://pkg.go.dev/github.com/tedla-brandsema/yoink@v0.2.0) · [Release history](../CHANGELOG.md)
