<!-- Generated from .readme/learn.tmpl with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Learn · One report at two depths

You want to publish one item from a team log. Your report includes a section,
and the section chooses the item. Run the commands from the repository root.

## Read the two inputs

The [report](../testdata/guide/report.txt) contains a single command.

```text
Release notes
.yoink parts/changes.txt
Ready to ship.
```

The [section](../testdata/guide/parts/changes.txt) contains a second command.

```text
Changes
.yoink ../log.txt /BEGIN/,/END/
```

The path `../log.txt` starts in `parts/`, where the section lives.
The address selects the lines between two markers in [the log](../testdata/guide/log.txt),
including the markers themselves. The markers end in `OMIT`, so they disappear
from the selected text. The missing draft files outside the range are never opened.

![The root loads the changes section at depth one. At depth two its command becomes Faster imports.](assets/depth.svg)

## Stop after one level

```sh
go run ./cmd/yoink testdata/guide/report.txt
```

```text
Release notes
Changes
.yoink ../log.txt /BEGIN/,/END/
Ready to ship.
```

The remaining command is literal text at the requested boundary. The run succeeded.
Try predicting which line changes when the command gets one more level.

## Follow the second include

```sh
go run ./cmd/yoink -depth 2 testdata/guide/report.txt
```

```text
Release notes
Changes
Faster imports.
Ready to ship.
```

With `-depth all` this report gives the same result. Its selected passage
has no more commands. [Depth and source locations](reference.md#depth-and-source-locations)
explains what changes when a file contains further includes.

## Embed Yoink in Go

Run `go run ./examples/compose` for the same expanded report. Pass the file name
alongside its reader so Yoink knows the base directory for relative includes.

```go
// Run from the repository root with go run ./examples/compose.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tedla-brandsema/yoink"
)

func main() {
	const name = "testdata/guide/report.txt"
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

The library returns a string. Here `fmt.Println` supplies the newline that
the CLI also adds. Next, [select a passage](cookbook.md#select-a-passage)
or [trace the work queue](architecture.md).
