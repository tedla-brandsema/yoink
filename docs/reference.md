# Yoink reference

## Command line

`yoink [-depth N|all] [-o output] [input]` reads a file or piped standard input.
Place flags before the input path. With stdin, relative includes start in the
current directory. By default the result goes to stdout. With `-o`, a successful
parse creates or truncates the named file. A write failure can leave partial data.
The CLI adds one newline. Invalid depth exits with status 2. File, parse and
output failures exit with status 1 and a diagnostic on stderr.

| Goal | CLI | Go |
| --- | --- | --- |
| Expand the root only | omit `-depth` or pass `-depth 1` | `Parse` or zero `Options` |
| Follow two levels | `-depth 2` | `Options{MaxDepth: 2}` |
| Follow every reachable level within limits | `-depth all` | `Options{MaxDepth: -1}` |

The CLI accepts positive decimal integers and lowercase `all`. Only the Go API
accepts zero and -1 as depth values or lets you customize resource budgets.

## Directives and addresses

Start the line in column one with `.yoink target [address]`. The target is a
single whitespace-delimited token. Use a relative filename or an HTTP(S) URL.
The optional sam-style address applies to the target, before expansion.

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
Use `\/` for a literal slash in a pattern. Whitespace between address tokens
is folded to a single space.

`+` and `-` move relative to a position. `$` denotes the end of the source.
`#2` advances by two Unicode code points and `$-#1` steps back one from the end.
The [address tests](../args_test.go) cover these offsets and invalid input.

Matches round out to complete lines. Both marker lines remain unless they
end exactly in `OMIT`. In the source text, comment prefixes and marker
names have no special meaning. See [quoting named regions](cookbook.md#quote-named-regions-from-source-code).
The Go fragments below illustrate signatures and error handling. The
[complete program](../examples/compose/main.go) runs from the repository root.

## Library API and errors

```go
func Parse(ctx context.Context, r io.Reader, name string) (string, error)
func ParseWithOptions(ctx context.Context, r io.Reader, name string, opts Options) (string, error)
```

Pass a non-nil context and reader. `name` identifies the source in errors and
provides the directory for relative local includes. Independent calls to `Parse`
can run concurrently. On failure, `Parse` returns an empty string and an error;
malformed input and ordinary cancellation do not exit the caller's process.
Errors retain the source filename and directive line, and wrap underlying errors
so callers can use `errors.Is` and `errors.As`.

For example, a caller can handle cancellation and continue serving other work:

```go
result, err := yoink.Parse(ctx, reader, "docs/input.txt")
if err != nil {
    if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
        return // the caller decides how to handle cancellation
    }
    fmt.Fprintln(os.Stderr, err)
    return
}
fmt.Print(result)
```

This fragment uses the standard `context`, `errors`, `fmt`, and `os` packages.
A missing include, unmatched address, malformed address, invalid regular expression,
or registered parser error rejects the entire composition. Unknown commands keep
the original line and produce a standard logger warning, on expandable lines.

## Custom commands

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

Existing `Parser` and `ParseFunc` callbacks remain supported. They must return
before `Parse` can return: Go cannot forcibly stop a blocked callback. A parser can
add cooperative cancellation by also implementing this optional interface:

```go
type ContextParser interface {
    ParseContext(ctx context.Context, fileName string, lineNumber int, inputLine string) (string, error)
}
```

Register it with `RegisterParser` as usual; it must still implement `Parser`.
Yoink calls `ParseContext` in preference to `Parse`. Check `ctx.Done()` or propagate
the context to blocking operations. Callbacks must join any goroutines they create
and synchronize their own mutable state; registered instances are shared across
commands and concurrent documents. Registration and lookup are synchronized, and
each document uses one registry snapshot. Invalid names passed to `RegisterParser`
remain programmer errors and panic. Panics in third-party callbacks are not recovered.

The input reader is caller-owned and is not closed by Yoink. Input and local-file
reads run synchronously, checking cancellation between reads. A blocked arbitrary
reader or filesystem system call must finish before cancellation can return; no
background reader is left behind. Local includes must be regular files. Yoink
closes files and HTTP response bodies before their workers finish.

## Composition and resource boundaries

`Parse` and the default CLI invocation remain flat: a directive inside included
content is emitted literally. `ParseWithOptions` and `-depth` enable recursion
as described in [Depth and source locations](#depth-and-source-locations). Root lines and included lines use LF output;
spaces within lines are preserved. Included lines ending exactly in `OMIT` are
removed, and leading/trailing empty included lines are trimmed. `Parse` does not
append a final newline; the CLI appends one. Root input retains the scanner's
roughly 64 KiB per-line limit and returns an error on oversized lines. Included
lines can be longer and are no longer silently truncated.

Local paths are relative to the source document. Remote includes support HTTP(S),
follow the default HTTP client's redirects, and require a final 2xx response.
Remote work retains the default limit of five concurrent requests across calls,
with a 200 ms delay per request after acquiring a slot. The legacy `Config` value
is consumed during package initialization; changing it later does not reconfigure
the built-in parser.

The compatible flat `Parse` API has no default HTTP timeout or response size
limit; use a deadline when needed. Recursive composition has shared finite budgets
and a timeout, described under [Shared resource budgets](#shared-resource-budgets). Documents and includes are held in memory. Yoink
is not a filesystem or network sandbox: paths may traverse directories or follow
symlinks, and URLs may reach internal services. Recursion lets one document reach
additional files and network endpoints. Applications handling untrusted documents
must enforce their own path, URL, and access policies; resource budgets do not
replace those controls.

## Depth and source locations

| `MaxDepth` | Meaning |
|---|---|
| `0` | Default to depth 1 |
| `1` | Flat: expand directives in the root only |
| `N >= 2` | Expand up to N inclusion levels |
| `-1` | Unlimited depth, subject to resource budgets and cycle detection |

Other negative depths are invalid. The root document has depth 0; a directive in
it includes a document at depth 1, whose directives include documents at depth 2.
At a finite boundary, remaining directives stay literal. Reaching that boundary
is successful composition, not an error.

In the [worked example](learn.md), the first include loads
`parts/changes.txt`. Its target `../log.txt` resolves relative to that file.
Yoink keeps original line numbers for diagnostics, even inside a selection.

The caller-owned root reader uses the directory of its supplied `name`. Loaded
recursive local sources use the canonical target file's directory: a file symlink
resolves its nested includes from the target directory, not the alias directory.
Directory symlink aliases therefore cannot grow the expansion path indefinitely.
Diagnostics and custom callbacks retain the source path used to reach the file.
The legacy flat `Parse` path remains unchanged.

For remote documents, a relative target resolves against the containing document's
HTTP(S) URL. After a redirect, the final response URL supplies that base. An
absolute HTTP(S) URL can be included from a local or remote document. Recursive
remote inclusion supports HTTP and HTTPS, not arbitrary URL schemes.

An address selects and rounds the source range first; OMIT filtering and trimming
of leading/trailing empty included lines happen before recursive expansion.
Directives in excluded ranges or removed OMIT lines do not run. Existing sam-style
address syntax and output ordering remain unchanged.

Registered `Parser`, `ParseFunc`, and `ContextParser` commands work inside expanded
sources without changes to their interfaces. Their generated output is inserted
literally, even if it contains `.yoink` text. Only actual built-in `.yoink`
inclusions establish another source document. Registering a custom replacement for
`yoink` therefore retains ordinary custom-parser output behavior.

## Repeated sources and cycles

Independent branches may include the same file repeatedly. Unlimited mode detects
a cycle only when the same expansion identity recurs in its active inclusion
ancestry. That identity includes the canonical file or URL, effective resolution base,
selected byte range, actual selected content, and root-versus-include filtering
mode (OMIT applies only to included content). Local identity canonicalization accounts for path
aliases and symlinks; remote identities use the final response URL.

This permits terminating range-selected self-inclusion, where the selected region
contains no further recursive directive. A genuine unlimited cycle returns an
error describing the inclusion chain; `errors.Is(err, yoink.ErrCycle)` identifies
it. Finite-depth requests may unfold repeated sources until their requested
boundary, within the same resource budgets.

The composer uses an explicit work queue and iterative output traversal rather
than recursive Go calls. Deep finite chains either complete within the budgets or
return a controlled limit error.

## Shared resource budgets

Recursion enables these finite defaults. Setting any budget field also enables
budgeted composition for flat depth; zero budget fields then use the defaults.
Negative budget values are invalid.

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
Input accounting covers the root and built-in source reads; custom parsers must
bound their own I/O as well as allocations.
Recognized nested directive lines must be shorter than 64 KiB to bound command
tokenization; ordinary included lines can be longer. Directives left literal at a
finite depth boundary are not parsed or subject to this command-line limit.

Budget failures return an empty result and a meaningful error. Use
`errors.Is(err, yoink.ErrLimitExceeded)` or `errors.As` with `*yoink.LimitError`;
its `Resource` and `Limit` fields identify the exhausted budget. The earlier of
the caller's context deadline and `Timeout` governs cooperative work, with
`context.DeadlineExceeded` remaining detectable through `errors.Is`.

Unlimited depth removes only the requested depth boundary. It does not remove
operation, byte, or time limits. All workers still finish before return, including
on a cycle, error, limit, or cancellation. Legacy callbacks and synchronous readers
or filesystem calls that ignore cancellation can delay completion beyond the
deadline; Go cannot forcibly stop those operations.
