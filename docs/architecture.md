# Yoink architecture

Yoink is a line-oriented document composition library with a small command-line
front end. The document determines **where** text belongs. A command parser
determines **what** goes there. This separation lets parsers read unrelated
sources concurrently while the library preserves the author's ordering.

The unit of work is a complete line. A command in column one occupies a
position in the document and can produce any number of lines. Yoink treats
the surrounding text as opaque. The application owns the syntax of the
finished document and decides whether its sources are trusted.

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
much work the whole composition can do. A flat document can use either
execution path.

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

The diagram shows why completion order is safe for placement but unsuitable
for numbering sections. A counter incremented inside a parser records
execution order. Use source positions or number the finished output.

## Which results can create more work?

The [source loader](../source.go) retains the location of each included
document. Relative paths resolve from that source. For HTTP redirects the
final URL supplies the base. The [address evaluator](../args.go) selects a
byte range. The loader rounds it to complete lines, filters lines ending in
`OMIT` and trims empty edges before child commands become eligible.

A built-in include can therefore yield another document. A custom parser
always yields final text, even when it returns a line starting with
`.yoink`. Replacing the built-in parser under the same name also replaces
its ability to introduce child documents.

In the [release notes lesson](learn.md), the selection excludes two
directives for missing files. Neither consumes an operation. Reading the
full source still counts against the [shared input budget](reference.md#shared-resource-budgets).

## Reuse and cycles

Unlimited expansion checks the active chain of ancestors. The identity
includes the source, resolution base, selected range, content and filtering
mode. Two independent branches may reuse a passage. Even a source that
includes a different part of itself can terminate. A global visited set
would reject these valid compositions. With finite depth the boundary
itself stops expansion. See [cycle rules](reference.md#repeated-sources-and-cycles).

## Completion and failure

A failure cancels sibling work. Started workers must finish before the
caller receives the error and an empty result. Earlier side effects of
custom commands remain. Use [cooperative cancellation](reference.md#cancellation-and-completion)
for blocking operations and defer irreversible work until composition succeeds.
