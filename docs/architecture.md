# Yoink architecture

Yoink can read several sources at once. It preserves the order of the
document even when the last source finishes first.

## Introduction

Imagine a report that opens with a summary from a web server and ends
with figures from a local file. The figures might arrive first. If
Yoink appended each result as it arrived, the order of the report
would depend on the speed of the network.

Instead, the parser remembers each command's position in the document.
The command supplies the text for that position. This separation also
lets Go applications [define commands](cookbook.md#add-a-command)
that compute text instead of reading it from a file.

The same rule applies when an included section contains its own
commands. Yoink reserves positions within the section before it
assembles the whole document.

## How a function reaches the README

In the [Quickstart](learn.md), the command-line tool reads `README.tmpl`
and writes the finished document to `README.md`. The template contains
this line inside a Markdown code block.

```text
.yoink examples/slug.go /^func Slug\(/,/^}/
```

1. The command-line tool opens `README.tmpl`. It passes both the text
   and the template's name to the library. The name tells the library
   which folder to search for included files.
2. The parser sees `.yoink` at the start of a line. It keeps that line's
   position between the Markdown backticks while the include is being read.
3. The built-in command opens `examples/slug.go` relative to the template.
   It takes the lines from `func Slug(` through the first closing brace in
   column one. The surrounding program stays in the source file.
4. The library returns the assembled text. Only then does the CLI open
   `README.md` for writing. The output path is relative to the folder
   where you ran the command.

Move the template to `templates/README.tmpl` and the include must point
up one folder to `../examples/slug.go`. The output stays put if you run
the command from the same folder. A missing input stops composition
before the output opens. An existing README can therefore survive a
failed run with its old contents. A failure during writing can leave a
partial file. See [output behavior](reference.md#command-line).

## Library and command line

The [CLI](../cmd/yoink/main.go) opens the root input, translates flags to
options and writes the result. A Go application can instead supply its own
reader, source name and context. It can also register commands and set
per-call budgets. Both entry points use the same library.

![Parse handles flat input. ParseWithOptions selects that path or a bounded composer. Both look up command parsers and preserve source positions.](assets/architecture.svg)

The [parser registry](../parser.go) maps command names to implementations.
The built-in `.yoink` command loads a source. Other commands can compute
replacement text without opening a file. Each composition takes one
snapshot of the registry before dispatch. A callback can change later
registrations without changing the mapping for the current document.

The snapshot copies the mapping, so two calls can still reach the same
parser instance. A function can capture state too. Keep mutable state
synchronized and decide whether it belongs to a single document or to the
whole process. See the [command recipe](cookbook.md#add-a-command).

## Two execution paths

[Option normalization](../options.go) chooses the execution path. Depth
controls which commands are eligible for expansion. Budgets control how
much work the whole composition can do.

These decisions are independent. If a Go application needs only
one level of includes but must cap the size of the result, it can set
`MaxOutputBytes` without increasing `MaxDepth`. This selects the
budgeted composer while leaving nested directives as text.

| | Flat parser | Budgeted composer |
| --- | --- | --- |
| Selected by | `Parse` or depth one with no explicit budgets | Recursion or any explicit budget |
| Representation | A slice of root lines | An ordered tree of text and reserved positions |
| Scheduling | A goroutine per recognized command | A coordinator, a queue and eight workers |
| Assembly | Replace the original line and join the slice | Walk the completed tree iteratively |

The [flat parser](../parser.go) can finish each command independently.
The [composer](../compose.go) must also handle commands that discover new
work. Its coordinator owns the output tree and queue. Workers release
source resources and return results to the coordinator. They never wait
for their own children, so deep nesting cannot occupy every worker with
parents waiting for a free slot.

![The coordinator reserves positions A and B. B finishes first, but assembly follows A then B.](assets/composition.svg)

In the diagram, think of `intro.txt` as the summary at the top of the
report and `notes.txt` as the figures at the bottom. The worker reading
the figures finishes first. Its result goes into the second position,
so the reader still sees the summary first.

This matters when numbering sections. A counter incremented inside
a parser records execution order. Use source positions or number the
finished output instead.

## Which results can create more work?

During recursive expansion, the [source loader](../source.go) retains
the location of each included
document. Relative paths resolve from that source. For HTTP redirects the
final URL supplies the base. The [address evaluator](../args.go) selects a
byte range. The loader rounds it to complete lines, filters lines ending in
`OMIT` and trims empty edges before child commands become eligible.

A built-in include can therefore yield another document. A custom parser
always yields final text, even when it returns a line starting with
`.yoink`. Replacing the built-in parser under the same name also replaces
its ability to introduce child documents.

In the [release notes example](cookbook.md#build-release-notes-with-nested-includes), the selection excludes two
directives for missing files. Neither consumes an operation. Reading the
full source still counts against the [shared input budget](reference.md#shared-resource-budgets).

## Reuse and cycles

A handbook can quote the same disclaimer in two chapters. Both
inclusions are legitimate because neither depends on the other.
If the disclaimer includes itself, however, following its directives
could go on forever.

At `-depth all`, Yoink checks each new selection against the selections
that led to it. A repetition on that path signals a cycle. Selecting
a different passage in the same file can still finish if that passage
contains no further directives. With a fixed depth, expansion stops
at the requested level. See [cycle detection](reference.md#repeated-sources-and-cycles).

## Completion and failure

A failure cancels sibling work. Started workers must finish before the
caller receives the error and an empty result. Earlier side effects of
custom commands remain. Use [cooperative cancellation](reference.md#cancellation-and-completion)
for blocking operations and defer irreversible work until composition succeeds.
