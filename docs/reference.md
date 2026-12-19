# Yoink API reference

Look up [command-line options](#command-line), [include syntax](#directives-and-addresses),
[Go functions and errors](#library-api-and-errors) or [limits](#shared-resource-budgets).

## Introduction

The command-line tool and Go library use the same directives to select
text. An **address** chooses which lines to include from a source.
**Depth** controls whether Yoink follows further directives in those
lines. These choices are independent.

| Question | Where to look |
| --- | --- |
| Where does the result go? | [Command line](#command-line) or [Go return values](#library-api-and-errors) |
| Why did a line disappear or stay literal? | [Selection and filtering](#directives-and-addresses) and [depth](#depth-and-source-locations) |
| Can my application supply text? | [Custom commands](#custom-commands) |
| What can a document read? | [Files, URLs and access](#composition-and-resource-boundaries) |
| How can I limit work? | [Resource budgets](#shared-resource-budgets) and [cancellation](#cancellation-and-completion) |

### Prerequisites

This reference covers v0.2.0. To run a complete example,
[install the command](installation.md) or [set up the Go library](cookbook.md#compose-a-file-in-go).
For exported Go types and methods, see the [package documentation](https://pkg.go.dev/github.com/tedla-brandsema/yoink@v0.2.0).

## Command line

`yoink [-depth N|all] [-o output] [input]`

| Argument | Effect |
| --- | --- |
| `-o output` | Creates or replaces the output file after composition succeeds. A relative path starts in the working directory. Without this flag the result goes to standard output. |
| `-depth N` | Follows at most N levels of includes. The default is one. |
| `-depth all` | Follows includes until completion, a cycle or a resource limit. |
| `input` | Reads one local file. If omitted, reads standard input from a pipe or redirection. |
| `-h` | Prints usage and flags to standard error and exits successfully. |

Choose an output path distinct from the template and all its inputs.
Yoink can overwrite either without prompting.

Place flags before the input path. Yoink reads the first positional
argument as the input file and ignores subsequent arguments.
For example, `yoink report.txt -o final.txt` prints the report to
standard output and leaves `final.txt` alone. To save it, use
`yoink -o final.txt report.txt`.

For includes in a file, relative paths start in that file's directory.
For standard input they start in the working directory. To read a URL,
put it in a `.yoink` directive inside the input document.

The CLI adds one newline. When you use `-o`, a failed parse leaves the
output file untouched. Shell redirection with `>` can truncate the
file before Yoink starts. A write failure can leave partial data.

| Exit status | Meaning |
| --- | --- |
| `0` | Success. An unknown command can still produce a warning and remain in the output. |
| `1` | Input, composition or output failure. Check standard error for the cause. |
| `2` | Invalid flag or depth. Check `yoink -h` for accepted values. |

| Goal | CLI | Go |
| --- | --- | --- |
| Expand the root only | omit `-depth` or pass `-depth 1` | `Parse` or zero `Options` |
| Follow two levels | `-depth 2` | `Options{MaxDepth: 2}` |
| Follow every reachable level within limits | `-depth all` | `Options{MaxDepth: -1}` |

The CLI accepts positive decimal integers and lowercase `all`. The Go API
also accepts `0` and `-1` for depth and lets you set [resource limits](#shared-resource-budgets).

## Directives and addresses

Start a line in column one with `.yoink target [address]`. Leading
spaces make the line ordinary text. The target is a filename relative
to the containing document or an HTTP(S) URL. Whitespace ends the
target, so use names without spaces. Quotes around a filename become
part of the name.

The optional address selects text before expansion. Line numbers start
at one and blank lines count. In `.yoink quatrains.txt 6,9` both line 6
and line 9 are included. Keep the comma next to its endpoints.
`6, 9` with a space is invalid.

| Address | Selection |
| --- | --- |
| omitted | Whole document |
| `2` | Second line |
| `2,4` | Lines two through four, inclusive |
| `2,` | From line two to the end |
| `/BEGIN/,/END/` | From the opening match through the closing match |

The [address evaluator](../args.go) implements a subset of the
[sam address language](https://plan9.io/sys/doc/sam/sam.html). Regular
expressions use Go syntax with multiline anchors. In `/^BEGIN OMIT$/,/^END OMIT$/`
the comma starts the second search at the end of the first match. A forward
search can wrap to the start. Reverse regular expression search is unsupported.
Use `\/` for a literal slash in a pattern. Yoink folds runs of whitespace in an address into one space, even inside a pattern.

`+` and `-` move relative to a position. `$` denotes the end of the source.
`#2` advances by two Unicode code points and `$-#1` steps back one from the end.
The [address tests](../args_test.go) cover these offsets and invalid input.

Yoink extends a match to complete lines, then drops included lines
ending exactly in `OMIT`. It removes empty lines at the edges of the
selection. Spaces after `OMIT` keep that line in the result. A line
containing only spaces also survives edge trimming. Those filters
apply to included content, even when you request the whole file.
The root document keeps its own marker lines.
[See how to quote named regions](cookbook.md#quote-named-regions-from-source-code).

A pattern matches text. For example, `/^func Slug/` also matches
`func Slugify`. Use `/^func Slug\(/` to require the opening parenthesis
in the [Quickstart](learn.md#2-write-the-readme-template).

## Library API and errors

Use `Parse` for a single level of includes. Use `ParseWithOptions`
when you need to follow nested includes or limit the work.
The signatures below are from package `yoink`. The [complete Go example](cookbook.md#embed-yoink-in-go)
shows how to supply a context, file and options.

```go
func Parse(ctx context.Context, r io.Reader, name string) (string, error)
func ParseWithOptions(ctx context.Context, r io.Reader, name string, opts Options) (string, error)
```

Pass a non-nil context and reader. The reader supplies the text. `name`
identifies the source in errors and supplies the folder for local includes.
If you open `docs/input.txt` and it includes `intro.txt`, pass
`docs/input.txt` as the name. Yoink will look for `docs/intro.txt`.
Passing only `input.txt` loses the folder. Independent calls to `Parse`
can run concurrently. On failure the result is an empty string.
Directive failures include the source name and line number. Wrapped
errors support `errors.Is` and `errors.As`.

| Condition | How to handle it |
| --- | --- |
| Missing input, invalid address, unmatched pattern or callback error | Check the reported source line. Correct the path, selection or callback before retrying. |
| A cycle with `MaxDepth: -1` | Test `errors.Is(err, yoink.ErrCycle)` and inspect the reported chain. |
| A resource limit | Declare `var limit *yoink.LimitError` and call `errors.As(err, &limit)`. Inspect `limit.Resource` and `limit.Limit` on success. |
| Cancellation or deadline | Test `errors.Is` with `context.Canceled` or `context.DeadlineExceeded`. The caller decides whether to retry. |

An unknown command is different. On lines eligible for expansion,
Yoink logs a warning through the standard Go logger and preserves
the line. A successful call can therefore contain a misspelled
directive. See [diagnosing unexpected output](cookbook.md#diagnose-an-unfinished-report).

## Custom commands

The Go application registers commands for the current process. The
separate CLI executable has its own registry.

```go
type Parser interface {
    Parse(fileName string, lineNumber int, inputLine string) (string, error)
}
type ParseFunc func(fileName string, lineNumber int, inputLine string) (string, error)

func RegisterParser(name string, parser Parser)
func RegisterParserFunc(name string, fn ParseFunc)
```

Register a name without its leading dot. For example, registering `hello`
matches `.hello Ada` at the beginning of a line. The callback receives the
source name, one-based line number and full command line. Return replacement
text and a nil error, or return an error to reject the document.

- `RegisterParserFunc` accepts a function with the signature shown by
  [the greeting example](cookbook.md#add-a-command).
- `RegisterParser` accepts a value implementing `Parser`. The same instance
  can receive concurrent calls. Registering the same name replaces the parser
  for future snapshots. Empty names and names beginning with a semicolon panic.
- Implement `ContextParser` as well for work that needs to stop early.

## Cancellation and completion

`Parse` joins every started parser worker before returning, including when a worker
fails or the context expires. The first reported worker error cancels sibling work.
HTTP requests, response reads, remote concurrency waits, and the per-request delay
honor cancellation. A successful return preserves document order even when callbacks
finish in another order. No successful partial result is returned on failure.

For a callback that can block, implement both `Parser` and the optional
`ContextParser` interface. Register the value with `RegisterParser`.
Yoink prefers `ParseContext` when available.

```go
type ContextParser interface {
    ParseContext(ctx context.Context, fileName string, lineNumber int, inputLine string) (string, error)
}
```

Pass the context to blocking operations or check `ctx.Done()`.
A callback must finish any work it starts. A blocked callback can
delay return even after the deadline. The caller owns the input
reader. Yoink checks cancellation between synchronous reads and
waits for blocked reads to finish. It closes files and HTTP response
bodies it opened itself.

A document uses a snapshot of the registry. Registrations made during
a callback affect later snapshots. Instances can be shared across
documents, so protect mutable state. Yoink does not recover panics
in third-party callbacks.

## Composition and resource boundaries

Only process input you trust. A directive can traverse directories,
follow symlinks and contact internal services. Each extra inclusion
level can expose additional files or endpoints. Applications that
accept external documents must enforce their own file and URL access
rules. The limits below control resource consumption.

- **Local files** must be regular files. Yoink reads the full file
  before selecting lines.
- **HTTP and HTTPS** requests use the default HTTP client, follow its
  redirect policy and require a final 2xx response. The built-in
  parser allows five simultaneous requests across calls and waits
  200 ms after acquiring a slot. Changing `Config` after package
  initialization has no effect on that parser.
- **Memory and time**. Yoink holds documents in memory. `Parse` and
  the default CLI have no built-in HTTP timeout or response size cap.
  A Go caller can supply a deadline or [explicit budgets](#shared-resource-budgets).
- **Text**. Yoink joins lines with LF. The library adds no final
  newline. The CLI adds one. Root input uses the Go scanner's roughly
  64 KiB limit per line. Ordinary included lines can be longer.

## Depth and source locations

| `MaxDepth` | Meaning |
|---|---|
| `0` | Default to depth 1 |
| `1` | Expand directives in the root only |
| `N >= 2` | Expand up to N inclusion levels |
| `-1` | Unlimited depth, subject to resource budgets and cycle detection |

Other negative values are invalid. The starting document has depth 0.
At a finite boundary, Yoink leaves further directives as text and
returns successfully. For instance, in the [release notes example](cookbook.md#build-release-notes-with-nested-includes),
depth 1 brings in `parts/changes.txt`. Depth 2 also follows its
directive to `../log.txt`. The caller can use `Parse` or zero-valued
`Options` for the first result.

| Source | Where relative targets start |
| --- | --- |
| Standard input to the CLI | The terminal's working directory |
| A local root document | The directory of its supplied name, even if that file is a symlink |
| A local file loaded during recursion | The directory of the actual file after resolving symlinks |
| A remotely included document | The final HTTP(S) URL after redirects |

The address and [line filters](#directives-and-addresses) run before
nested commands. A directive outside the selection or removed by a
filter never runs. Diagnostics and callbacks keep the original source
line numbers.

Only the built-in `.yoink` command creates a new source for expansion.
Custom commands supply final text, even when it begins with `.yoink`.
This also applies if you replace the built-in parser under the name
`yoink`.

## Repeated sources and cycles

Two sections can include the same file independently. In unlimited
mode Yoink reports a cycle when a selection repeats along the same
chain of includes. The comparison uses the canonical file or final
URL, resolution base, selected byte range, content and filtering mode.
A file can include a different passage of itself if that passage ends
the chain.

With a finite depth, Yoink follows repeated sources until it reaches
the requested level or a resource limit. [Reproduce a cycle and fix it](cookbook.md#break-a-cycle).

## Shared resource budgets

Following more than one level or setting any nonzero budget enables
all four limits. Zero budget fields then take the defaults. Negative
budget values are invalid. For example, `yoink.Options{MaxOutputBytes: 1024}`
keeps one level of includes and caps the result at 1 KiB.

| Option | Default | Maximum override |
|---|---:|---:|
| `MaxOperations` | 10,000 recognized command invocations | 1,000,000 |
| `MaxInputBytes` | 32 MiB | 1 GiB |
| `MaxOutputBytes` | 32 MiB | 1 GiB |
| `Timeout` | 30 seconds | 24 hours |

All limits are shared across the complete call, including parallel branches.
Operations count built-in inclusions and registered custom commands. Input bytes
include the root, entire fetched sources before address selection, and repeated
reads of the same source. At most one additional byte may be read on an input-limit
failure to distinguish EOF from excess data. Output bytes count the final expanded
result, including newline separators and custom-parser output.

A pool of eight workers bounds concurrent execution in budgeted mode.
The operation limit bounds the total number of commands.
Remote requests also retain the shared five-request throttle. Output size is
checked before final string allocation, without repeatedly copying intermediate
expanded documents. A custom parser allocates its own result before Yoink can
check that result's size, so custom code remains responsible for its allocations.
Input accounting covers the root and built-in source reads. Custom parsers must
bound their own I/O as well as allocations.
Recognized nested directive lines must be shorter than 64 KiB to bound command
tokenization. Ordinary included lines can be longer. At the requested
depth boundary a remaining directive counts as ordinary text.

For an operation or byte limit, test `errors.Is(err, yoink.ErrLimitExceeded)`
or inspect the [limit details](#library-api-and-errors). The earlier of
the caller's deadline and `Timeout` governs cooperative work. Check
`errors.Is(err, context.DeadlineExceeded)` for a timeout. Blocking
readers or callbacks can [delay completion](#cancellation-and-completion)
past that deadline.
