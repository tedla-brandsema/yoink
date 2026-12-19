<!-- Generated from .readme/cookbook.tmpl with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Cookbook

[Choose an example](#find-an-example) to assemble a document, quote a
passage, extend Yoink in Go or diagnose an unexpected result.

## Introduction

Which part of your document changes independently of the rest? That
question helps you decide what to put in a separate file and how to
bring it back into the document.

- **Different documents share a source.** A teacher preparing two handouts can
  [assemble the full poem](#assemble-a-document-from-two-files) from
  separate files and [quote a stanza](#select-a-passage) from one of
  them. Both handouts pick up corrections when regenerated.
- **The passage moves.** If the code above a constant changes often,
  [select a named region](#quote-named-regions-from-source-code) so
  the documentation follows the constant as it moves.
- **A section has its own inputs.** A release announcement might
  belong to a section shared across reports. [Follow nested includes](#build-release-notes-with-nested-includes)
  to bring that section and its contents into the finished document.
- **The text must be computed.** A [custom Go command](#add-a-command)
  can generate a greeting or count occurrences while Yoink reads the document.

### Prerequisites

Choose an example first. Unless it explicitly builds on another one,
start in a fresh folder so files from a previous run cannot affect the result.

- **Command-line (CLI) examples**. [Open a terminal in a new folder](installation.md#open-a-terminal).
  If `yoink -h` prints `Usage:`, use the **Installed** row.
  Otherwise [download Yoink](installation.md#choose-a-download) or copy the
  executable from the Quickstart into this folder. Run `./yoink -h` on
  Linux or macOS, or `.\yoink.exe -h` in PowerShell. Once you see `Usage:`,
  use the download row for your system. Run only the commands in your row.
- **Go examples**. [Open a terminal in a new folder](installation.md#open-a-terminal).
  Run `go version` and check for [Go 1.24.4 or newer](https://go.dev/dl/).
  You'll need internet access to add the library. You can skip the CLI download.
  For each standalone example, run the Go commands one at a time.
  `go mod init` creates a module in the current folder. `go get` adds
  Yoink to it. `go run` builds and runs the named program. If a folder
  already has a `go.mod` file, skip `go mod init`.

Right-click each data link and choose **Save Link As**. Save the files in
your working folder with the names shown. Use `ls` to check for unexpected
extensions such as `.txt.txt`. For Go programs, save the code shown here
under the filename used in the command. The linked repository programs
show how to run from a checkout. The versions below accept the files
in your working folder.

## Find an example

1. [Assemble a document from two files](#assemble-a-document-from-two-files)
2. [Write a composed document](#write-a-composed-document)
3. [Compose a file in Go](#compose-a-file-in-go)
4. [Include a remote section](#include-a-remote-section)
5. [Select a passage](#select-a-passage)
6. [Rearrange lines without changing the source](#rearrange-lines-without-changing-the-source)
7. [Quote named regions from source code](#quote-named-regions-from-source-code)
8. [Add a command](#add-a-command)
9. [Read local files in a custom parser](#read-local-files-in-a-custom-parser)
10. [Build release notes with nested includes](#build-release-notes-with-nested-includes)
11. [Diagnose an unfinished report](#diagnose-an-unfinished-report)
12. [Combine sections at different depths](#combine-sections-at-different-depths)

---

**Example 1 of 12**

## Assemble a document from two files

[CLI setup](#prerequisites)

Suppose you want to publish Shakespeare’s *Sonnet 18* in full and also quote
parts of it elsewhere. Keep the verses in two files. Let each document
choose the passages and the order in which they appear.

Save these three files side by side or copy the text below.

**[quatrains.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/quatrains.txt)** contains the first twelve lines.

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

**[couplet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/couplet.txt)** contains the closing two.

```text
So long as men can breathe or eyes can see,
So long lives this, and this gives life to thee.
```

**[sonnet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/sonnet.txt)** is the document you give to Yoink.
It supplies the title, byline and spacing. Each line starting with
`.yoink` names a file to insert at that position.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

.yoink quatrains.txt

.yoink couplet.txt
```

Assemble the poem and compare the result with [complete.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/complete.txt).

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink sonnet.txt` |
| Windows PowerShell download | `.\yoink.exe sonnet.txt` |
| Installed | `yoink sonnet.txt` |

The terminal should show the title and all fourteen lines in order.
Yoink looks for both files beside `sonnet.txt`, even when you run
the command from another folder and give it a path to `sonnet.txt`.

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

---

**Example 2 of 12**

## Write a composed document

[CLI setup](#prerequisites)

To share a finished poem with someone who doesn't use Yoink, produce
one file with all the verses in it. Save [sonnet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/sonnet.txt), [quatrains.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/quatrains.txt), [couplet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/couplet.txt) together in your working folder.
Put `-o published.txt` before the input filename. This writes the poem
to `published.txt` and keeps the instructions in `sonnet.txt` for the
next run. An existing `published.txt` will be replaced.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -o published.txt sonnet.txt` |
| Windows PowerShell download | `.\yoink.exe -o published.txt sonnet.txt` |
| Installed | `yoink -o published.txt sonnet.txt` |

On success, the terminal stays quiet. Open `published.txt` and look for the
whole poem. Change the title in `sonnet.txt` and run the command again. The new
title appears in `published.txt`. Both source files still contain just the
verses.

---

**Example 3 of 12**

## Compose a file in Go

[Go setup](#prerequisites)

Suppose your application needs to send a poem in an email. You want
the finished text in memory so you can pass it to the mailer.
`yoink.Parse` returns a string. This program prints that string so
you can inspect it before using it elsewhere.

Save [sonnet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/sonnet.txt),
[quatrains.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/quatrains.txt) and
[couplet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/couplet.txt) in your working folder.
Save this version of the [sample program](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/main.go)
as `sonnet.go` beside the three files.

The open file supplies the text. Its name tells Yoink where to look for
the other two files. The program also sets a 30-second deadline so it
can cancel work if a source takes too long to respond.

```go
// Run with go run sonnet.go sonnet.txt beside the downloaded files.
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

Run these commands in the folder containing `sonnet.go`. Skip the first
if you already have a `go.mod`.

```sh
go mod init example.com/poem
go get github.com/tedla-brandsema/yoink@v0.2.0
go run sonnet.go sonnet.txt
```

Compare the output with [complete.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/complete.txt). To quote just the second stanza, save
[excerpt.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/excerpt.txt) in the same folder and run
`go run sonnet.go excerpt.txt`. You should see “From Sonnet 18” and
four lines. Only the input changed.

---

**Example 4 of 12**

## Include a remote section

[CLI setup](#prerequisites)

If another project maintains the verses, you can read them directly
from its repository. Save [remote.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/remote.txt)
in your working folder. Its two includes use GitHub URLs that name a
specific commit. That keeps the reading sheet reproducible. Later
edits in the other repository only reach your sheet when you change
the URLs to a newer revision and rerun Yoink.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

.yoink https://raw.githubusercontent.com/tedla-brandsema/examples/09ac204cfe3066571ed3d2cc659c1a87a1ba9caf/yoink/1_local/data/sonnet-18-quatrains.txt

.yoink https://raw.githubusercontent.com/tedla-brandsema/examples/09ac204cfe3066571ed3d2cc659c1a87a1ba9caf/yoink/1_local/data/sonnet-18-rhyming-couplet.txt
```

With network access, run the CLI using only the downloaded file.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink remote.txt` |
| Windows PowerShell download | `.\yoink.exe remote.txt` |
| Installed | `yoink remote.txt` |

Look for the complete poem ending in “So long lives this, and this gives
life to thee.” If you see an HTTP error, open the URL in the error to
check whether the file is reachable.

To edit the opening verses locally while still fetching the couplet,
save [quatrains.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/quatrains.txt) beside `remote.txt`.
In `remote.txt`, replace the **first** directive with `.yoink quatrains.txt`.
Edit the first verse in the local file and repeat the command. Only the
opening should change.

If you have the [Go example](#compose-a-file-in-go) set up, put
`remote.txt` beside `sonnet.go` and run `go run sonnet.go remote.txt`.
For the mixed version, copy your edited `quatrains.txt` there too.

For nested remote files, the final URL after redirects determines the base
for child paths. See [source locations](reference.md#depth-and-source-locations)
and [access considerations](reference.md#composition-and-resource-boundaries).

---

**Example 5 of 12**

## Select a passage

[CLI setup](#prerequisites)

To print just the second stanza for a reading sheet, save [excerpt.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/excerpt.txt) beside [quatrains.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/quatrains.txt). The numbers after the filename select the first and last lines to copy.

```text
From Sonnet 18

.yoink quatrains.txt 6,9
```

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink excerpt.txt` |
| Windows PowerShell download | `.\yoink.exe excerpt.txt` |
| Installed | `yoink excerpt.txt` |

Compare the result with [selected.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/selected.txt). The first quatrain occupies lines 1 through 4. The blank line counts as
line 5. The address `6,9` includes both endpoints.

```text
From Sonnet 18

Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;
```

If the source gains a preface, those line numbers will point at the wrong
passage. [Select by markers](#rearrange-lines-without-changing-the-source)
when the source is likely to change.

### Update two documents with one edit

Start with the [reading sheet](#select-a-passage). Keep `excerpt.txt`
and `quatrains.txt` together and add
[sonnet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/sonnet.txt) and
[couplet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/couplet.txt) there. You now have a
reading sheet and a full poem that both draw from `quatrains.txt`.
The reading sheet selects four lines. The poem uses the entire file.

Run the pair of commands for your setup, one at a time. The first
prints the full poem. The second prints the reading sheet.

| How you run Yoink | Full poem | Reading sheet |
| --- | --- | --- |
| Linux or macOS download | `./yoink sonnet.txt` | `./yoink excerpt.txt` |
| Windows PowerShell download | `.\yoink.exe sonnet.txt` | `.\yoink.exe excerpt.txt` |
| Installed | `yoink sonnet.txt` | `yoink excerpt.txt` |

Suppose you're preparing an edition with modernized spelling.
In `quatrains.txt`, change `dimm'd` to `dimmed` on line 7 and save it.
Run both commands again. Look for `complexion dimmed` in both results.
The titles still differ, and the reading sheet still contains only
four lines of verse. All you edited was `quatrains.txt`.

If you save the results to files, [rebuild both files](#write-a-composed-document)
after a change. An earlier output stays as it was until you regenerate it.

---

**Example 6 of 12**

## Rearrange lines without changing the source

[CLI setup](#prerequisites)

For a classroom exercise, put the second quatrain first, insert the
couplet, then read the third and first quatrains. Keep the original poem
in order and make the reading order a property of the exercise.

Save [stanzas.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/stanzas.txt), [couplet.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/couplet.txt), [remix.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/remix.txt) together.
Open `stanzas.txt`, a copy of the quatrains
with a pair of unique markers around each one. The second looks like this.

```text
#START stanza-2 OMIT
Sometime too hot the eye of heaven shines,
And often is his gold complexion dimm'd;
And every fair from fair sometime declines,
By chance or nature’s changing course untrimm'd;
#END stanza-2 OMIT
```

The file `remix.txt` selects the passages
in reading order.

```text
Sonnet 18: Shall I compare thee to a summer’s day?
By William Shakespeare

.yoink stanzas.txt /START stanza-2/,/END stanza-2/

.yoink couplet.txt

.yoink stanzas.txt /START stanza-3/,/END stanza-3/

.yoink stanzas.txt /START stanza-1/,/END stanza-1/
```

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink remix.txt` |
| Windows PowerShell download | `.\yoink.exe remix.txt` |
| Installed | `yoink remix.txt` |

Compare with [remixed.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/sonnet/remixed.txt). Read `/START stanza-2/,/END stanza-2/` as two searches. The first finds
the opening marker. The comma starts the second search after that match.
Yoink rounds the selection out to full lines, including both markers.
Neither pattern needs to match the whole line. The `#` is just text.
The final `OMIT` has a separate job. It tells Yoink to discard each
marker line after selecting the passage.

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

---

**Example 7 of 12**

## Quote named regions from source code

[CLI setup](#prerequisites)

Line numbers drift as a file grows. If you own the source, put stable,
distinct names in ordinary comments. Save [settings.go](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/guide/settings.go) and [regions.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/guide/regions.txt) together.
The file `settings.go`
declares retries first and workers second. The worker section looks like this.

```go
// START workers OMIT
const Workers = 8

// END workers OMIT
```

`START` and `END` are words we chose. The `//` prefix makes each marker
a Go comment. A shell script could use `#`. The regular expressions only
need to match the identifying part of each line.

The document `regions.txt` quotes the two regions
in the opposite order.

```text
.yoink settings.go /START workers/,/END workers/
.yoink settings.go /START retries/,/END retries/
```

Run the document through Yoink.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink regions.txt` |
| Windows PowerShell download | `.\yoink.exe regions.txt` |
| Installed | `yoink regions.txt` |

```go
const Workers = 8
const Retries = 3
```

Yoink first rounds each match out to whole lines, including the comment
prefix. Then it removes lines ending in `OMIT`. If you want the comments
to appear too, remove ` OMIT` from both worker comments and repeat
the command. The addresses still match the words in the comments.

This cookbook uses the same two addresses to include the constants directly
from the Go source. Change `const Workers = 8` to `const Workers = 12` in `settings.go`
and run the command again. The first constant changes and `Retries` stays at three.

---

**Example 8 of 12**

## Add a command

[Go setup](#prerequisites)

Imagine preparing a welcome letter for review. You need to greet the
recipient by name and tell the reviewer which lines need attention.
Define `.hello` to produce the greeting and put `.count` wherever you
want a line number. The reviewer also needs the total number of marks.

Save [welcome.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/commands/welcome.txt) in your working folder. Save the program below as `commands.go` there. This version adapts the [checkout example](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/commands/main.go) to accept a filename.
Check that `welcome.txt` contains these three lines.

```text
.hello Ada
.count
.count
```

The standard CLI does not know these names. The program below registers
them before calling `yoink.Parse`.
The greeting needs only the current line. The two `.count` commands
share a counter. For each one, the callback returns the source line
number. The program prints the total after both have finished.

```go
// Run with go run commands.go welcome.txt beside the downloaded files.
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
	name := "examples/commands/welcome.txt"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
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

With Go 1.24.4 or newer and internet access, run the following commands.
If the folder already has a `go.mod`, skip the first line.

```sh
go mod init example.com/welcome
go get github.com/tedla-brandsema/yoink@v0.2.0
go run commands.go welcome.txt
```

```text
Hello, Ada!
Source line 2
Source line 3
Calls: 2
```

Compare with [commands.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/guide/commands.txt). Change `Ada` in `welcome.txt` to your name and add a third `.count`
on line 4. Save the file and rerun `go run commands.go welcome.txt`.
The greeting changes, `Source line 4` appears and the total becomes three.

Yoink can call the same counter concurrently. The atomic counter keeps the
total correct. The line numbers come from the input, so they stay
in order even if the last callback finishes first.
[See how Yoink preserves order](architecture.md#two-execution-paths).

---

**Example 9 of 12**

## Read local files in a custom parser

Suppose several letters should greet the same person. Keep the name
in one file so that a correction applies to every letter you generate.

This variation uses the [greeting program](#add-a-command). Complete
its first run, then stay in that folder with `commands.go`, `go.mod`
and `welcome.txt`. Save `Ada` in a new file named `name.txt`.
In `commands.go`, replace the lines from `yoink.RegisterParserFunc("hello"`
through the closing `})` just above `c := new(counter)` with the code below.

```go
	yoink.RegisterParserFunc("hello", func(_ string, _ int, _ string) (string, error) {
		name, err := os.ReadFile("name.txt")
		if err != nil {
			return "", err
		}
		return "Hello, " + strings.TrimSpace(string(name)) + "!", nil
	})
```

Save the program. Run `go run commands.go welcome.txt`. Change `Ada` in `name.txt` to
`Grace` and run it again. The greeting changes to `Hello, Grace!` even
though the letter hasn't changed. The new handler ignores the name on
the `.hello` line. It reads `name.txt` from the terminal's current folder
each time. If the file is missing, restore it there and retry.

The built-in include opens its own file for each read. If you write a
custom command, give concurrent calls independent file offsets. Sharing
one buffered reader can interleave reads. Open and close a file per call
or use independent sections of a shared `io.ReaderAt`.

Repeated reads can exhaust file descriptors. Bound concurrent opens before
opening the files and release each slot after closing its file. The built-in
HTTP throttle does not cover custom I/O. Synchronize writes separately or
defer them until the composition succeeds.

---

**Example 10 of 12**

## Build release notes with nested includes

[CLI setup](#prerequisites)

You are writing release notes for your users. Your team keeps a log of work in progress. Both the release notes and
the weekly report need the same announcement, “Faster imports.”
If you copy the sentence into both documents, a correction to the log
can leave you with two outdated copies. Including the whole log would
bring draft material along with it.

Yoink lets you keep the wording in the log and choose where it appears.
A line beginning with `.yoink` tells Yoink to replace that line with text
from another file. Here, `report.txt` supplies the opening and closing lines.
It includes `parts/changes.txt`, a shared section that supplies the
“Changes” heading and selects the passage between two markers in `log.txt`.
The weekly report could include that same section under its own opening.

Why does depth matter? The report points to the section, and the section
points to the log. At the default depth of one, Yoink follows the first
link and leaves the section’s command in the output. A depth of two reaches
the sentence you want to publish. The markers decide **which lines** to
take from the log. Depth decides **how far** to follow the includes.

### Read the three inputs

Save [report.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/guide/report.txt) and [log.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/guide/log.txt) together. Run `mkdir parts` in your terminal, then save [changes.txt](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/guide/parts/changes.txt) inside `parts`.
Run `ls`. You should see `report.txt`, `log.txt` and `parts` together.
If you see only `changes.txt`, run `cd ..` and check again.

![From parts/changes.txt, ../log.txt goes up one folder to log.txt beside report.txt.](assets/paths.svg)

`report.txt` contains a single command.

```text
Release notes
.yoink parts/changes.txt
Ready to ship.
```

`parts/changes.txt` contains a second command.

```text
Changes
.yoink ../log.txt /BEGIN/,/END/
```

Open `log.txt` and find `Faster imports.` between `BEGIN OMIT` and `END OMIT`.
The path `../log.txt` starts in `parts/`, where the section lives.
The address selects the lines between two markers in `log.txt`,
including the markers themselves. The markers end in `OMIT`, so they disappear
from the selected text. The lines naming `internal-draft.txt` and `internal-plans.txt` fall
outside the selection. You do not need to download those files.

![The root loads the changes section at depth one. At depth two its command becomes Faster imports.](assets/depth.svg)

### Stop after one level

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink report.txt` |
| Windows PowerShell download | `.\yoink.exe report.txt` |
| Installed | `yoink report.txt` |

```text
Release notes
Changes
.yoink ../log.txt /BEGIN/,/END/
Ready to ship.
```

The report now contains the “Changes” heading. Yoink copied the section
including its directive, then stopped at the default depth of one.
Try predicting which line changes when the command gets one more level.

### Follow the second include

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -depth 2 report.txt` |
| Windows PowerShell download | `.\yoink.exe -depth 2 report.txt` |
| Installed | `yoink -depth 2 report.txt` |

```text
Release notes
Changes
Faster imports.
Ready to ship.
```

With `-depth all` this report gives the same result. Its selected passage
has no more commands. [Depth and source locations](reference.md#depth-and-source-locations)
explains what changes when a file contains further includes.

Try changing only `Faster imports.` in `log.txt` to `CSV imports are faster.`
and repeat the depth-two command. The new wording appears under “Changes”
even though you edited neither the report nor its changes section.
Restore the original sentence before continuing.

### Embed Yoink in Go

To produce the same release notes in a Go application, start with
[the three input files](#read-the-three-inputs) and [Go](#prerequisites).
Save the program below as `compose.go` beside `report.txt`. It adapts the
[checkout example](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/examples/compose/main.go) to accept a filename.

```go
// Run with go run compose.go report.txt beside the downloaded files.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tedla-brandsema/yoink"
)

func main() {
	name := "testdata/guide/report.txt"
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	file, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	opts := yoink.Options{MaxDepth: 2}
	result, err := yoink.ParseWithOptions(context.Background(), file, name, opts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

Run these commands from the folder containing `report.txt`. Skip the first
line if you already have a `go.mod`.

```sh
go mod init example.com/report
go get github.com/tedla-brandsema/yoink@v0.2.0
go run compose.go report.txt
```

Look for “Faster imports.” under “Changes”. The option `MaxDepth: 2`
follows both includes. Change it to `1`, save `compose.go` and run
`go run compose.go report.txt` again. The directive from `parts/changes.txt`
now appears where the announcement was.

The library returns a string. Here `fmt.Println` supplies the newline that
the CLI also adds. Next, [select a passage](cookbook.md#select-a-passage)
or [trace the work queue](architecture.md).

---

**Example 11 of 12**

## Diagnose an unfinished report

[CLI setup](#prerequisites)

A report that still shows a directive and a command that fails with
an error need different fixes. Read the terminal message first.

| What you see | What to check |
| --- | --- |
| The output contains an indented `.yoink` line | Remove spaces before the dot in the source document and rerun. |
| A warning says `unknown command` | Check the spelling. A command registered in your Go program is only available to that program. |
| A valid directive from a second file appears with no warning | Check the [two runs of the release report](#stop-after-one-level). If you trust the next file, follow one more level. |
| An error says `no match for` | Open the file named in the directive and compare the marker text with the pattern. Increasing depth cannot fix a missing marker. |
| An error says `inclusion cycle` | Follow the filenames in the error to find the directive that leads back to an earlier selection. Remove it or select a smaller passage. |
| A [resource limit](reference.md#shared-resource-budgets) is exceeded | Check which limit the error names. A one-line selection still reads the entire input file. |

### Break a cycle

In a [new folder with Yoink](#prerequisites), save a plain-text file
named `loop.txt` containing only `.yoink loop.txt`.
Run the command for your setup.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -depth all loop.txt` |
| Windows PowerShell download | `.\yoink.exe -depth all loop.txt` |
| Installed | `yoink -depth all loop.txt` |

The diagnostic includes `inclusion cycle` and the filename `loop.txt`
more than once. Following the include would bring Yoink right back
to the same instruction. The command exits with status 1. Replace the contents
of `loop.txt` with `Ready to ship.` and rerun the same command.
You'll see the sentence once because the file no longer includes itself.

---

**Example 12 of 12**

## Combine sections at different depths

A strategy document and a standalone chapter share an overview. The
overview itself quotes an economics brief. You want the finished document
to contain that detail without including the rest of the brief.

Start in a [fresh folder with Yoink](#prerequisites).
Save [grand-vision.md](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/recursive/grand-vision.md) and [stage-1.md](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/recursive/stage-1.md) together.
Run `mkdir sections` and then `mkdir knowledge`. Save [overview.md](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/recursive/sections/overview.md) in `sections` and
[economy.md](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/recursive/knowledge/economy.md) in `knowledge`.

Follow the longest chain from `grand-vision.md`. It includes part of
`stage-1.md`, which includes `sections/overview.md`, which quotes
`knowledge/economy.md`. Other passages in the brief are included
directly. The same file can appear at different depths.

Run the depth-two command for your setup. Between “Prepare the reusable
unit.” and “Deliver the reusable unit.” look for a directive beginning
with `.yoink ../knowledge/economy.md`.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -depth 2 grand-vision.md` |
| Windows PowerShell download | `.\yoink.exe -depth 2 grand-vision.md` |
| Installed | `yoink -depth 2 grand-vision.md` |

Now expand three levels. The directive should become “Selected supporting detail.”

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -depth 3 grand-vision.md` |
| Windows PowerShell download | `.\yoink.exe -depth 3 grand-vision.md` |
| Installed | `yoink -depth 3 grand-vision.md` |

Compare the output with [expected.md](https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/testdata/recursive/expected.md).
The source files mention other files such as `absent-before.md`.
They are outside the selected passages, so Yoink never opens them.
