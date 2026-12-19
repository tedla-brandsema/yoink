<!-- Generated from .readme/cookbook.tmpl with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Cookbook

Start with the three files below or jump to [embedding Yoink in Go](#compose-a-file-in-go),
[remote files](#include-a-remote-section), [extracting a passage](#select-a-passage),
[reordering stanzas](#rearrange-lines-without-changing-the-source),
[quoting source code](#quote-named-regions-from-source-code) or
[custom commands](#add-a-command).

## Assemble a document from two files

Suppose you want to publish Shakespeare’s *Sonnet 18* in full and also quote
parts of it elsewhere. Keep the verses in two files. Let each document
choose the passages and the order in which they appear.

Open [examples/sonnet](../examples/sonnet/). The files are ready to use.
To follow along in your own directory, save the next three blocks under
the indicated names, side by side.

**[quatrains.txt](../examples/sonnet/quatrains.txt)** contains the first twelve lines.

```text
Shall I compare thee to a summer’s day?
Thou art more lovely and more temperate:
Rough winds do shake the darling buds of May,
And summer’s lease hath all too short a date;

Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;

But thy eternal summer shall not fade,
Nor lose possession of that fair thou ow’st;
Nor shall death brag thou wander’st in his shade,
When in eternal lines to time thou grow’st:
```

**[couplet.txt](../examples/sonnet/couplet.txt)** contains the closing two.

```text
So long as men can breathe or eyes can see,
So long lives this, and this gives life to thee.
```

**[sonnet.txt](../examples/sonnet/sonnet.txt)** is the root document. It owns
the title, the byline and the spacing between sections.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

.yoink quatrains.txt

.yoink couplet.txt
```

With [Yoink installed](../README.md#install), run this beside the three files.

```sh
yoink sonnet.txt
```

Alternatively, run `go run ./cmd/yoink examples/sonnet/sonnet.txt` from
the repository root. Yoink resolves both paths relative to `sonnet.txt`.
It replaces each command with the contents of the named file.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

Shall I compare thee to a summer’s day?
Thou art more lovely and more temperate:
Rough winds do shake the darling buds of May,
And summer’s lease hath all too short a date;

Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;

But thy eternal summer shall not fade,
Nor lose possession of that fair thou ow’st;
Nor shall death brag thou wander’st in his shade,
When in eternal lines to time thou grow’st:

So long as men can breathe or eyes can see,
So long lives this, and this gives life to thee.
```

## Write a composed document

Save the result separately so that the next build can still read the
original commands.

```sh
yoink -o published.txt sonnet.txt
```

Change the title in `sonnet.txt` and run the command again. The new
title appears in `published.txt`. Both source files still contain just the
poem. An existing output file is overwritten on a successful composition.

## Compose a file in Go

Use the library when the finished text belongs in your application.
The [complete program](../examples/sonnet/main.go) opens the root file
and passes its name alongside the reader. The reader supplies the text.
The name tells Yoink where to look for the other two files.

```go
// Run from the repository root with go run ./examples/sonnet.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/tedla-brandsema/yoink"
)

func main() {
	name := "examples/sonnet/sonnet.txt"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	file, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	text, err := yoink.Parse(ctx, file, name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)
}
```

Run `go run ./examples/sonnet` from the repository root for the same
poem. To use the program in your own Go module, [install the library](../README.md#install),
save the code as `main.go` and run `go run main.go sonnet.txt` beside your
files. The optional argument lets you use the following recipes unchanged.

## Include a remote section

If someone else maintains the verses, replace either local path with
an HTTPS URL. The [remote version](../examples/sonnet/remote.txt)
fetches both parts from a pinned revision of the original examples.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

.yoink https://raw.githubusercontent.com/tedla-brandsema/examples/09ac204cfe3066571ed3d2cc659c1a87a1ba9caf/yoink/1_local/data/sonnet-18-quatrains.txt

.yoink https://raw.githubusercontent.com/tedla-brandsema/examples/09ac204cfe3066571ed3d2cc659c1a87a1ba9caf/yoink/1_local/data/sonnet-18-rhyming-couplet.txt
```

With network access, run `yoink remote.txt` beside the file or use the Go program from the repository root.

```sh
go run ./examples/sonnet examples/sonnet/remote.txt
```

The result is the same fourteen lines and heading. To keep the opening
verses local and fetch only the couplet, change the first command back to
`.yoink quatrains.txt`. The Go program stays the same.

For nested remote files, the final URL after redirects determines the base
for child paths. See [source locations](reference.md#depth-and-source-locations)
and [access considerations](reference.md#composition-and-resource-boundaries).

## Select a passage

Back in `examples/sonnet/`, you need the second quatrain for a reading sheet. Save
[excerpt.txt](../examples/sonnet/excerpt.txt) beside the original files.

```text
From Sonnet 18

.yoink quatrains.txt 6,9
```

```sh
yoink excerpt.txt
```

The first quatrain occupies lines 1 through 4. The blank line counts as
line 5. The address `6,9` includes both endpoints.

```text
From Sonnet 18

Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;
```

If the source gains a preface, those line numbers will point at the wrong
passage. Use named regions when the source is likely to change.

## Rearrange lines without changing the source

For a classroom exercise, put the second quatrain first, insert the
couplet, then read the third and first quatrains. Keep the original poem
in order and make the reading order a property of the exercise.

Open [stanzas.txt](../examples/sonnet/stanzas.txt), a copy of the quatrains
with a pair of unique markers around each one. The second looks like this.

```text
#START stanza-2 OMIT
Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;
#END stanza-2 OMIT
```

The [exercise file](../examples/sonnet/remix.txt) selects the passages
in reading order.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

.yoink stanzas.txt /START stanza-2/,/END stanza-2/

.yoink couplet.txt

.yoink stanzas.txt /START stanza-3/,/END stanza-3/

.yoink stanzas.txt /START stanza-1/,/END stanza-1/
```

```sh
yoink remix.txt
```

Read `/START stanza-2/,/END stanza-2/` as two searches. The first finds
the opening marker. The comma starts the second search after that match.
Yoink rounds the selection out to full lines, including both markers.
It then removes lines ending exactly in `OMIT`. That is why neither the
`#` prefix nor the `OMIT` suffix appears in the address.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;

So long as men can breathe or eyes can see,
So long lives this, and this gives life to thee.

But thy eternal summer shall not fade,
Nor lose possession of that fair thou ow’st;
Nor shall death brag thou wander’st in his shade,
When in eternal lines to time thou grow’st:

Shall I compare thee to a summer’s day?
Thou art more lovely and more temperate:
Rough winds do shake the darling buds of May,
And summer’s lease hath all too short a date;
```

Remove ` OMIT` from the two markers around stanza 2 and run the same file.
Both marker lines now appear around the opening verse. A space after
`OMIT` also keeps the line. See the [address reference](reference.md#directives-and-addresses).

## Quote named regions from source code

Line numbers drift as a file grows. If you own the source, put stable,
distinct names in ordinary comments. The [settings file](../testdata/guide/settings.go)
declares retries first and workers second. The worker section looks like this.

```go
// START workers OMIT
const Workers = 8

// END workers OMIT
```

`START` and `END` are words we chose. The `//` prefix makes each marker
a Go comment. A shell script could use `#`. The regular expressions only
need to match the identifying part of each line.

This [root document](../testdata/guide/regions.txt) quotes the two regions
in the opposite order.

```text
.yoink settings.go /START workers/,/END workers/
.yoink settings.go /START retries/,/END retries/
```

Run this recipe from the repository root.

```sh
go run ./cmd/yoink testdata/guide/regions.txt
```

```go
const Workers = 8
const Retries = 3
```

Yoink first rounds each match out to whole lines, including the comment
prefix. Then it removes lines ending in `OMIT`. Remove that suffix from
both worker comments and those comments appear around the constant.
The addresses still match because they never depended on the suffix.

This cookbook uses the same technique. Open its [template](../.readme/cookbook.tmpl)
and find the two `.yoink` lines that select the constants. They read the
actual Go file when you rebuild the page. To preview the result without
overwriting the cookbook, run this from the repository root.

```sh
go run ./cmd/yoink .readme/cookbook.tmpl
```

## Add a command

A welcome letter needs a personalized greeting and a count of the lines
marked for review. In [welcome.txt](../examples/commands/welcome.txt),
`.hello` takes a name and each `.count` marks its own position.

```text
.hello Ada
.count
.count
```

The stock CLI has no registration for these names. Register them before
calling `yoink.Parse` in [your program](../examples/commands/main.go).
The greeting needs only the current line. The counter needs one instance
shared by every invocation in the document.

```go
// Run from the repository root with go run ./examples/commands.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/tedla-brandsema/yoink"
)

type counter struct{ calls atomic.Int64 }

func (c *counter) Parse(_ string, line int, _ string) (string, error) {
	c.calls.Add(1)
	return "Source line " + strconv.Itoa(line), nil
}

func main() {
	yoink.RegisterParserFunc("hello", func(_ string, _ int, input string) (string, error) {
		return "Hello, " + strings.TrimSpace(strings.TrimPrefix(input, ".hello")) + "!", nil
	})
	c := new(counter)
	yoink.RegisterParser("count", c)
	const name = "examples/commands/welcome.txt"
	input, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer input.Close()
	result, err := yoink.Parse(context.Background(), input, name)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
	fmt.Println("Calls:", c.calls.Load())
}
```

Run the program from the repository root.

```sh
go run ./examples/commands
```

```text
Hello, Ada!
Source line 2
Source line 3
Calls: 2
```

Change Ada to your own name and add a third `.count` line. The greeting
changes and the final total becomes three. Both callbacks can run concurrently. The atomic counter protects the total,
but an increment cannot tell you which command came first in the document.
The example prints source positions inside the callbacks and reads the
total after parsing returns. The [execution model](architecture.md) explains
why the labels are stable.

## Read local files in a custom parser

The built-in include opens its own file for each read. If you write a
custom command, give concurrent calls independent file offsets. Sharing
one buffered reader can interleave reads. Open and close a file per call
or use independent sections of a shared `io.ReaderAt`.

Repeated reads can exhaust file descriptors. Bound concurrent opens before
opening the files and release each slot after closing its file. The built-in
HTTP throttle does not cover custom I/O. Synchronize writes separately or
defer them until the composition succeeds.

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
