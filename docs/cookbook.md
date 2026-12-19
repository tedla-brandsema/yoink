<!-- Generated from .readme/cookbook.tmpl with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Cookbook

Run these recipes from the repository root with Go 1.24.4 or newer.

## Select a passage

The [team log](../testdata/guide/log.txt) contains unpublished lines outside
the region bounded by `BEGIN OMIT` and `END OMIT`. To extract just the
published item, pipe one instruction to the CLI.

```sh
printf '%s\n' '.yoink testdata/guide/log.txt /BEGIN/,/END/' | go run ./cmd/yoink
```

The result is `Faster imports.` The address includes both marker lines.
Their final word removes them. A space after `OMIT` would keep the line.
For an excerpt with no markers, use line numbers such as `2,4`.
To rearrange excerpts, put separate commands in the desired output order.
See the [address reference](reference.md#directives-and-addresses).

## Rearrange lines without changing the source

To move the last line to the top, request lines three and one in that order.
The second line of the report contains a command. Neither selection includes it.

```sh
printf '%s\n' '.yoink testdata/guide/report.txt 3' '.yoink testdata/guide/report.txt 1' | go run ./cmd/yoink
```

```text
Ready to ship.
Release notes
```

## Write a composed document

Run `go run ./cmd/yoink -depth all -o release.txt testdata/guide/report.txt`
to create or overwrite `release.txt`. Its bytes should match the
[expanded report](../testdata/guide/expanded.txt). Supplying the input filename
preserves the base directory for relative paths. Piping that same report
from a different directory can change which files are found.

## Include a remote section

A remote command uses the same address syntax as a local one. For example,
`.yoink https://docs.example.invalid/latest` illustrates the URL form.
The guide test substitutes an in-memory HTTP transport. The request redirects
to `/v2/section.txt`, which includes `detail.txt`. At depth two the child
comes from `/v2/detail.txt`. The output is `Remote detail.`

Run `go test ./docs -run TestRemoteSection -v` to follow the example offline.
For a real application, choose trusted targets and set a deadline. See
[source locations](reference.md#depth-and-source-locations).

## Add a command

Use a function for a stateless greeting. Use a shared parser instance for
an aggregate count. Run `go run ./examples/commands`.

```go
// Run from the repository root with go run ./examples/commands.
package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync/atomic"

	"github.com/tedla-brandsema/yoink"
)

type counter struct{ calls atomic.Int64 }

func (c *counter) Parse(_ string, line int, _ string) (string, error) {
	c.calls.Add(1)
	return fmt.Sprintf("Source line %d", line), nil
}

func main() {
	yoink.RegisterParserFunc("hello", func(_ string, _ int, input string) (string, error) {
		return "Hello, " + strings.TrimSpace(strings.TrimPrefix(input, ".hello")) + "!", nil
	})
	c := new(counter)
	yoink.RegisterParser("count", c)
	input := strings.NewReader(".hello Ada\n.count\n.count")
	result, err := yoink.Parse(context.Background(), input, "welcome.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
	fmt.Println("Calls:", c.calls.Load())
}
```

```text
Hello, Ada!
Source line 2
Source line 3
Calls: 2
```

Both callbacks can run concurrently. The atomic counter protects the total,
but an increment cannot tell you which command came first in the document.
The example prints source positions inside the callbacks and reads the
total after parsing returns. The [execution model](architecture.md) explains
why the labels are stable.

## Diagnose an unfinished report

- A literal command at a finite boundary means the requested depth was
  reached. Compare with [the two runs](learn.md) before increasing the depth.
- For a cycle, inspect the reported chain. Break the back edge or select
  a passage that excludes it. In Go, check `errors.Is(err, yoink.ErrCycle)`.
- For a [limit error](reference.md#shared-resource-budgets), use `errors.As`
  to inspect the resource. Selecting one line still requires reading the source.
- On cancellation, discard the result and check the context. A custom
  parser that blocks must cooperate for prompt shutdown.

Run `go test ./docs -run TestFailurePaths -v` for the cycle, operation limit
and cancellation cases.
