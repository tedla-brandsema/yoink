<!-- Generated from .readme/learn.tmpl with Yoink. Run go test ./docs -run TestPublishedPages -update. -->
# Quickstart

Generate a README that shows the function from a runnable example.
Change the function and see when the published snippet needs a refresh.

## Introduction

Suppose your README shows how a function called `Slug` turns a page title like
“Go Tips” into `Go-Tips` for a URL. You change the function to return
lowercase text, `go-tips`. Your tests pass, but a reader using the
function shown in your README still gets `Go-Tips`. The tests ran the example
in `examples/`. The README still has yesterday's copy.

You can give Yoink the job of copying the function. Keep the prose and
the code block in a template called `README.tmpl`. Inside the code block,
put a single line that tells Yoink where to find `Slug`. Each time you
run Yoink, it reads the current function and writes a new `README.md`
that GitHub can display.

You'll start with the original function so you can see exactly when the
README falls behind and what brings it back up to date.

### Prerequisites

You need a plain-text editor and Yoink. You can generate and update the README
without a GitHub account, a copy of the repository or a Go installation.
If you have Go, you can also run the sample program.

#### Open a terminal in your project folder

Create a new folder called `yoink-demo` and [open a terminal in it](installation.md#open-a-terminal).
Run `pwd`. The path should end in `yoink-demo`. Run `ls` to list the
contents. If a README already exists, choose another empty folder.
This exercise writes a new `README.md`.

#### Install Yoink

If this is your first time using Yoink, [download and check Yoink v0.2.0](installation.md#choose-a-download).
Put the executable in `yoink-demo` and come back here after the help
command prints `Usage:`. Use the download row for your system below.

If you already installed Yoink, run `yoink -h`. If you see `Usage:`,
choose **Installed** below. If the shell can't find the command,
[set up the executable](installation.md) first.

## 1. Create the example

Run `mkdir examples` in your terminal. This creates a subfolder. Your
terminal stays in `yoink-demo`.

In your text editor, paste the program below and save it as `slug.go`
inside `examples`. In Notepad, choose **All files** when saving.
In TextEdit, choose **Format > Make Plain Text** before pasting.

```go
package main

import (
	"fmt"
	"strings"
)

func Slug(title string) string {
	return strings.Join(strings.Fields(title), "-")
}

func main() {
	fmt.Println(Slug("Go  Tips"))
}
```

After saving, run `ls examples` in the terminal. If you see `slug.go.txt`,
rename it to `slug.go` in your file manager.

The title in `main` contains two spaces. `strings.Fields` splits it into words and
`strings.Join` puts a single hyphen between them. If you have Go installed,
run `go run examples/slug.go`. It prints `Go-Tips`. Yoink only needs to
read the file, so you can continue without running the program.

## 2. Write the README template

In the editor, create a second plain-text file. Save it as `README.tmpl`
in `yoink-demo`, beside the `examples` folder. Copy everything below,
including both lines of backticks. Those lines tell GitHub to display
the function as Go code. Start the `.yoink` line at the left edge.

````markdown
# Page titles

Join the words in a title with hyphens.

```go
.yoink examples/slug.go /^func Slug\(/,/^}/
```
````

Read the directive from left to right. The path starts in the folder
containing the template. The two patterns after it select a range of
lines in the Go file.

- `/^func Slug\(/` finds a line starting with `func Slug(`. The `^`
  anchors the match to the beginning of a line. The backslash makes
  the opening parenthesis literal, so a function named `Slugify` won't match.
- `/^}/` stops at the next closing brace in the first column.

Yoink copies both matching lines and everything between them.
This works because the function in this example ends with a brace on
its own line. Yoink matches text, so a one-line function needs a
different pattern. For more control, [mark a region explicitly](cookbook.md#quote-named-regions-from-source-code).

## 3. Generate README.md

Run `ls` in the terminal. Look for `README.tmpl` and `examples`
side by side. If you see only `slug.go`, run `cd ..` to go up one
folder and check again.

The name after `-o` is the output. Yoink will replace `README.md`
if it exists. Keep `README.tmpl` and `examples/slug.go` out of that
output position or you will overwrite your inputs. The last name is
the template to read. Run just the command in your row.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -o README.md README.tmpl` |
| Windows PowerShell download | `.\yoink.exe -o README.md README.tmpl` |
| Installed | `yoink -o README.md README.tmpl` |

On success the terminal stays quiet. Open `README.md` in your editor.
The file should contain this Markdown.

````markdown
# Page titles

Join the words in a title with hyphens.

```go
func Slug(title string) string {
	return strings.Join(strings.Fields(title), "-")
}
```
````

The code block contains `Slug`. The imports and `main` stay in the
runnable example. They fall outside the two lines you matched.

If the error mentions `open README.tmpl`, run `ls`. If you see
`README.tmpl.txt`, rename it to `README.tmpl`. If the error mentions
`examples/slug.go`, run `ls examples` and check the filename. After
fixing it, repeat the command in your row and open `README.md` again.

If the output still shows `.yoink`, check that the directive begins
in the first column of `README.tmpl`. Remove any spaces before the dot,
save the template and run the command again.

## 4. Change the code once

In your editor, replace the return line in `examples/slug.go` with
this line and save the file.

```go
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
```

If you have Go, run `go run examples/slug.go` again. It prints `go-tips`.

What do you expect to see in `README.md` right now? Open it before
running Yoink. It still says `strings.Fields(title)`. Saving the Go file
changes the program. Yoink only reads that file when you run it.

Regenerate the README using the same row as before.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -o README.md README.tmpl` |
| Windows PowerShell download | `.\yoink.exe -o README.md README.tmpl` |
| Installed | `yoink -o README.md README.tmpl` |

Reopen `README.md` and look for `strings.ToLower(title)`. You changed
the function once, in the runnable example. For a wording change, edit
`README.tmpl` and run the same command. Edits made directly to
`README.md` disappear the next time you generate it.

## What if the template moves?

**Optional.** You already have a working README. Try this variation to
see how Yoink finds files in a project with several folders.

Suppose you put `README.tmpl` in a new `templates` folder and leave
`examples` where it is. Which path in the template needs to change?

Yoink starts looking for `examples/slug.go` beside the template.
An error mentioning `templates/examples/slug.go` tells you where it
looked. Use `../examples/slug.go` in the directive. The `..` goes up
one folder from `templates`. Keep `-o README.md` because the output
path starts in the terminal's current folder.

To try it, run `mkdir templates` in `yoink-demo`. In your file manager,
move `README.tmpl` into `templates`. Open the moved file, change the
path as shown above and replace `# Page titles` with
`# Lowercase page titles`. Save it, then run the command from `yoink-demo`.

| How you run Yoink | Command |
| --- | --- |
| Linux or macOS download | `./yoink -o README.md templates/README.tmpl` |
| Windows PowerShell download | `.\yoink.exe -o README.md templates/README.tmpl` |
| Installed | `yoink -o README.md templates/README.tmpl` |

Check for the new heading in `yoink-demo/README.md`. A failed include
can leave the old file in place, so seeing the file alone doesn't tell
you whether the update worked. [Follow the paths through Yoink](architecture.md#how-a-function-reaches-the-readme).

## Keep the README in sync

If you're working in the demo folder, you're done. You can delete the
folder when you no longer need the example.

For a real project, add the template, the example and the generated
README to Git. Your code tests can still pass if someone forgets to
regenerate the README. A separate continuous integration (CI) check
can catch that mistake by rebuilding the file and comparing it with
the committed version.

Use a clean checkout with Git and [Yoink installed](installation.md#install-with-go).
The example below assumes `README.tmpl` is in the project root and
`yoink -h` works there. For the optional layout, use `templates/README.tmpl`
as the input instead. Run both commands from the project root and
configure CI to stop on the first failure.

```sh
yoink -o README.md README.tmpl
git diff --exit-code -- README.md
```

If the two copies match, Git prints nothing and exits with status 0.
If the checked-in README is stale, Git shows the changed lines and exits
with status 1. Regenerate locally and commit the updated README.

Next, [quote several regions from one file](cookbook.md#quote-named-regions-from-source-code)
or [follow an include inside another file](cookbook.md#build-release-notes-with-nested-includes).
