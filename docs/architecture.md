# Architecture · How Yoink keeps things in order

Two includes appear in a report. The first loads a large file and the
second returns immediately. The fast result belongs in the second position
even if it arrives first. Yoink determines placement when it reads the
command, before the work completes.

## Two execution paths

The CLI opens the input, translates the flags into Go options and writes
the result. The library owns the composition. Both paths take a snapshot of
the registered parsers, so a registration made during a callback cannot
change the remaining commands in that document.

- **Flat parsing.** With no budgets and a depth of one, each recognized
  command can run in its own goroutine. Its result replaces the corresponding
  line. Yoink waits for callbacks before joining the lines.
- **Budgeted composition.** Recursion or an explicit budget selects a
  coordinator and a bounded worker pool. The coordinator records literal
  text and reserves positions for commands. Workers return either a source
  to inspect or text ready for insertion.

![In budgeted composition, a coordinator reserves positions. Workers can finish B before A. Assembly follows A then B.](assets/composition.svg)

## Which results can create more work?

A built-in include carries its source location. Yoink selects the requested
range, rounds to lines, filters OMIT lines and trims empty edges before
looking for child commands. A directive outside the range never enters the
queue. The [release notes example](learn.md) uses this property to exclude
two missing files.

When the depth allows another level, the coordinator expands the selected
source into the original position. A worker need not wait for a child to
complete. This leaves workers free even when the document is many levels
deep. Custom parsers return final text. Even a result beginning with
`.yoink` stays literal.

## Reuse and cycles

A report can quote the same shared passage in its introduction and conclusion.
Those are independent branches. A global list of visited files would reject
the second quotation. Instead, unlimited expansion checks the active chain
of ancestors, including the selected range and content. See the
[cycle rules](reference.md#repeated-sources-and-cycles).

## Completion and failure

Once all positions have been filled, the coordinator walks the output tree
in source order and writes the final string. A callback that assigns a running
number can still produce surprising numbers. Position is deterministic,
callback timing is not. Use a source line number for a stable label or number
the finished output.

A failure cancels sibling work. Started workers must finish before the
caller receives the error and an empty result. Earlier side effects of
custom commands remain. Use [cooperative cancellation](reference.md#cancellation-and-completion)
for blocking operations and defer irreversible work until composition succeeds.
