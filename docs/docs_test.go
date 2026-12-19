package docs_test

import (
	"context"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/tedla-brandsema/yoink"
)

var update = flag.Bool("update", false, "regenerate guides from local sources")

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPublishedPages(t *testing.T) {
	const guide = "../testdata/guide/"
	const sonnet = "../examples/sonnet/"
	for _, p := range []struct {
		template, target string
		includes         []string
	}{
		{"YOINKME.md", "../README.md", []string{sonnet + "excerpt.txt", sonnet + "selected.txt"}},
		{"learn.tmpl", "learn.md", []string{"../examples/readme/examples/slug.go", "../examples/readme/README.tmpl", "../examples/readme/README.md"}},
		{"cookbook.tmpl", "cookbook.md", []string{
			sonnet + "quatrains.txt", sonnet + "couplet.txt", sonnet + "sonnet.txt", sonnet + "complete.txt",
			sonnet + "main.go", sonnet + "remote.txt", sonnet + "excerpt.txt", sonnet + "selected.txt",
			sonnet + "remix.txt", sonnet + "remixed.txt",
			guide + "regions.txt", guide + "settings.go /START workers/,/END workers/",
			guide + "settings.go /START retries/,/END retries/",
			"../examples/commands/welcome.txt", "../examples/commands/main.go", guide + "commands.txt",
			guide + "report.txt", guide + "parts/changes.txt", guide + "flat.txt", guide + "expanded.txt", "../examples/compose/main.go",
		}},
	} {
		t.Run(p.target, func(t *testing.T) {
			name := filepath.Join("..", ".readme", p.template)
			src := read(t, name)
			if p.target == "cookbook.md" {
				src = numberRecipes(t, src)
			}
			// Bind each slot to its intended local fixture. Swapping the two
			// expected outputs must fail even after the pages are regenerated.
			i := 0
			for _, line := range strings.Split(src, "\n") {
				if !strings.HasPrefix(line, ".yoink") {
					continue
				}
				if i >= len(p.includes) || line != ".yoink "+p.includes[i] {
					t.Fatalf("unexpected template command %q", line)
				}
				i++
			}
			if i != len(p.includes) {
				t.Fatalf("missing include %s", p.includes[i])
			}
			text, err := yoink.Parse(t.Context(), strings.NewReader(src), name)
			if err != nil {
				t.Fatal(err)
			}
			want := text + "\n"
			if *update {
				if err := os.WriteFile(p.target, []byte(want), 0644); err != nil {
					t.Fatal(err)
				}
			} else if read(t, p.target) != want {
				t.Fatalf("stale %s: run go test ./docs -run TestPublishedPages -update", p.target)
			}
		})
	}
}

// Number the template before expanding includes so headings in example
// files cannot create new recipes. Keep the titles stable for incoming links.
func numberRecipes(t *testing.T, src string) string {
	t.Helper()
	preamble, body, ok := strings.Cut(src, "<!-- recipes -->\n\n## ")
	if !ok {
		t.Fatal("expected a recipe heading after the cookbook marker")
	}
	recipes := strings.Split(body, "\n## ")
	var out strings.Builder
	out.WriteString(preamble)
	out.WriteString("## Find an example\n\n")
	for i, recipe := range recipes {
		title, _, _ := strings.Cut(recipe, "\n")
		fmt.Fprintf(&out, "%d. [%s](#%s)\n", i+1, title, headingID(title))
	}
	for i, recipe := range recipes {
		fmt.Fprintf(&out, "\n---\n\n**Example %d of %d**\n\n## %s", i+1, len(recipes), recipe)
	}
	return out.String()
}

const report = "report.txt"

// Bind executable examples to reviewed arguments. Never run shell text from Markdown.
func TestGuideCommands(t *testing.T) {
	const generate = "-o README.md README.tmpl"
	const install = "go install github.com/tedla-brandsema/yoink/cmd/yoink@v0.2.0\nyoink -h"
	const dep = "\ngo get github.com/tedla-brandsema/yoink@v0.2.0\n"
	commands := regexp.MustCompile("(?s)```sh\n(.*?)\n```")
	for page, expected := range map[string][]string{
		"../README.md":    nil,
		"index.md":        nil,
		"reference.md":    nil,
		"installation.md": {install},
		"learn.md":        {"yoink " + generate + "\ngit diff --exit-code -- README.md"},
		"cookbook.md": {
			"go mod init example.com/poem" + dep + "go run sonnet.go sonnet.txt",
			"go mod init example.com/welcome" + dep + "go run commands.go welcome.txt",
			"go mod init example.com/report" + dep + "go run compose.go report.txt"},
	} {
		source := read(t, page)
		if page == "learn.md" && !strings.Contains(source, "\n# Quickstart\n") {
			t.Error("learn.md: expected the title Quickstart")
		}
		_, intro, found := strings.Cut(source, "\n## Introduction\n")
		intro, _, _ = strings.Cut(intro, "\n## ")
		_, prereqs, ok := strings.Cut(intro, "\n### Prerequisites\n")
		if !found {
			t.Errorf("%s: missing Introduction", page)
		} else if !ok && page != "index.md" {
			t.Errorf("%s: missing Prerequisites under Introduction", page)
		}
		if page == "index.md" {
			// The overview routes readers to setup without requiring tools.
			if !strings.Contains(source, "](installation.md)") {
				t.Error("missing installation destination")
			}
		} else if page != "installation.md" && !strings.Contains(prereqs, "installation.md") {
			t.Errorf("%s: missing route to downloads", page)
		}
		got := commands.FindAllStringSubmatch(source, -1)
		if len(got) != len(expected) {
			t.Errorf("%s: unexpected shell block count %d", page, len(got))
			continue
		}
		for i, cmd := range expected {
			if got[i][1] != cmd {
				t.Errorf("%s: expected %q, got %q", page, cmd, got[i][1])
			}
		}
	}

	// Match each row to its installation route, including the second generation.
	for page, args := range map[string][]string{
		"learn.md":     {generate, generate, "-o README.md templates/README.tmpl"},
		"../README.md": {"excerpt.txt"},
		"cookbook.md": {
			"sonnet.txt", "-o published.txt sonnet.txt", "remote.txt", "excerpt.txt",
			"sonnet.txt", "excerpt.txt", "remix.txt", "regions.txt",
			report, "-depth 2 " + report, "-depth all loop.txt",
			"-depth 2 grand-vision.md", "-depth 3 grand-vision.md",
		},
	} {
		source := read(t, page)
		for label, exe := range map[string]string{
			"Linux or macOS download":     "./yoink",
			"Windows PowerShell download": `.\yoink.exe`,
			"Installed":                   "yoink",
		} {
			prefix := "| " + label + " | "
			var got []string
			for _, line := range strings.Split(source, "\n") {
				if val, ok := strings.CutPrefix(line, prefix); ok {
					got = append(got, strings.Split(strings.TrimSuffix(val, " |"), " | ")...)
				}
			}
			if len(got) != len(args) {
				t.Fatalf("%s: %s has %d commands, want %d", page, label, len(got), len(args))
			}
			for i, arg := range args {
				if want := "`" + exe + " " + arg + "`"; got[i] != want {
					t.Errorf("%s: %s command %d: got %q, want %q", page, label, i+1, got[i], want)
				}
			}
		}
	}
}

func TestDownloads(t *testing.T) {
	const release = "https://github.com/tedla-brandsema/yoink/releases/download/v0.2.0/"
	page := read(t, "installation.md")
	if !strings.Contains(page, "("+release+"SHA256SUMS)") {
		t.Error("missing release checksums")
	}
	for system, check := range map[string]string{"darwin": "shasum -a 256", "linux": "sha256sum", "windows": "Get-FileHash -Algorithm SHA256"} {
		for _, arch := range []string{"amd64", "arm64"} {
			file := "yoink_0.2.0_" + system + "_" + arch
			if system == "windows" {
				file += ".zip"
			} else {
				file += ".tar.gz"
			}
			if !strings.Contains(page, "("+release+file+") | `"+check+" "+file+"`") {
				t.Errorf("missing download or mismatched checksum command for %s", file)
			}
		}
	}
}

func TestGuide(t *testing.T) {
	// Run the CLI and examples without requiring a global installation.
	cookbook := read(t, "cookbook.md")
	flat := read(t, "../testdata/guide/flat.txt")
	expanded := read(t, "../testdata/guide/expanded.txt")
	reordered := read(t, "../testdata/guide/reordered.txt")
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "-buildvcs=false")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOBIN", t.TempDir())
	bin := filepath.Join(os.Getenv("GOBIN"), "yoink")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.CommandContext(t.Context(), "go", "install", "../cmd/yoink").CombinedOutput(); err != nil {
		t.Fatalf("install: %v %s", err, out)
	}
	t.Run("download", func(t *testing.T) { checkREADME(t, bin, true) })
	t.Run("installed", func(t *testing.T) { checkREADME(t, bin, false) })

	// Exercise the downloaded examples against this checkout without a network
	// dependency. Only the temporary copy gets a local module replacement.
	t.Chdir(saveExamples(t))
	if out, err := exec.CommandContext(t.Context(), "go", "mod", "init", "example.com/report").CombinedOutput(); err != nil {
		t.Fatalf("init: %v %s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), "go", "mod", "edit", "-require=github.com/tedla-brandsema/yoink@v0.2.0", "-replace=github.com/tedla-brandsema/yoink="+root).CombinedOutput(); err != nil {
		t.Fatalf("link local Yoink: %v %s", err, out)
	}
	run := func(input, want string, cmd string, args ...string) {
		t.Helper()
		proc := exec.CommandContext(t.Context(), cmd, args...)
		proc.Stdin = strings.NewReader(input)
		out, err := proc.CombinedOutput()
		if err != nil || string(out) != want {
			t.Fatalf("%s %v: got %q (%v), want %q", cmd, args, out, err, want)
		}
	}
	source := read(t, report)
	for _, tc := range []struct {
		depth      int
		flag, want string
	}{
		{0, "", flat}, {1, "1", flat}, {2, "2", expanded}, {-1, "all", expanded},
	} {
		var args []string
		if tc.flag != "" {
			args = []string{"-depth", tc.flag}
		}
		run("", tc.want, bin, append(args, report)...)
		got, err := yoink.ParseWithOptions(t.Context(), strings.NewReader(source), report, yoink.Options{MaxDepth: tc.depth})
		if err != nil || got+"\n" != tc.want {
			t.Errorf("API depth %d: %q, %v", tc.depth, got, err)
		}
	}
	run(".yoink log.txt /BEGIN/,/END/\n", "Faster imports.\n", bin)
	run(".yoink "+report+" 3\n.yoink "+report+" 1\n", reordered, bin)
	run("", "const Workers = 8\nconst Retries = 3\n", bin, "regions.txt")
	dst := filepath.Join(t.TempDir(), "release.txt")
	// The first positional argument ends flag parsing.
	run("", flat, bin, report, "-o", dst)
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("unexpected output for trailing -o: %v", err)
	}
	run("", "", bin, "-depth", "all", "-o", dst, report)
	if read(t, dst) != expanded {
		t.Error("wrong output file contents")
	}
	run("", expanded, "go", "run", "compose.go", "report.txt")

	// Only the log changes. A flat include never reaches the edited sentence.
	log := read(t, "log.txt")
	edited := strings.Replace(log, "Faster imports.", "CSV imports are faster.", 1)
	if err := os.WriteFile("log.txt", []byte(edited), 0600); err != nil {
		t.Fatal(err)
	}
	run("", flat, bin, report)
	run("", "Release notes\nChanges\nCSV imports are faster.\nReady to ship.\n", bin, "-depth", "2", report)
	if err := os.WriteFile("log.txt", []byte(log), 0600); err != nil {
		t.Fatal(err)
	}

	run("", read(t, "complete.txt"), "go", "run", "sonnet.go", "sonnet.txt")
	run("", read(t, "selected.txt"), "go", "run", "sonnet.go", "excerpt.txt")
	for name, want := range map[string]string{"sonnet": "complete", "excerpt": "selected", "remix": "remixed"} {
		run("", read(t, want+".txt"), bin, name+".txt")
	}
	checkSonnet(t, bin, cookbook)

	depthTwo := strings.Replace(read(t, "expected.md"), "Selected supporting detail.",
		".yoink ../knowledge/economy.md /BEGIN DETAIL OMIT/,/END DETAIL OMIT/", 1)
	run("", depthTwo, bin, "-depth", "2", "grand-vision.md")
	run("", read(t, "expected.md"), bin, "-depth", "3", "grand-vision.md")
	run("", read(t, "commands.txt"), "go", "run", "commands.go", "welcome.txt")
	editedLetter := strings.Replace(read(t, "welcome.txt"), "Ada", "Grace", 1) + ".count\n"
	if err := os.WriteFile("edited.txt", []byte(editedLetter), 0600); err != nil {
		t.Fatal(err)
	}
	run("", "Hello, Grace!\nSource line 2\nSource line 3\nSource line 4\nCalls: 3\n",
		"go", "run", "commands.go", "edited.txt")

	// Exercise the reviewed local-file variant of the greeting example.
	const handler = `	yoink.RegisterParserFunc("hello", func(_ string, _ int, _ string) (string, error) {
		name, err := os.ReadFile("name.txt")
		if err != nil {
			return "", err
		}
		return "Hello, " + strings.TrimSpace(string(name)) + "!", nil
	})`
	if !strings.Contains(cookbook, handler) {
		t.Fatal("file greeting differs from tested fragment")
	}
	program := read(t, "commands.go")
	start, rest, found := strings.Cut(program, "\tyoink.RegisterParserFunc(")
	_, end, closed := strings.Cut(rest, "\n\t})")
	if !found || !closed {
		t.Fatal("missing original greeting")
	}
	if err := os.WriteFile("commands.go", []byte(start+handler+end), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Ada", "Grace"} {
		if err := os.WriteFile("name.txt", []byte(name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		run("", strings.Replace(read(t, "commands.txt"), "Ada", name, 1), "go", "run", "commands.go", "welcome.txt")
	}
}

// Follow the quickstart in a fresh directory. Compare both the checked-in
// README and the result of changing only the runnable example.
func checkREADME(t *testing.T, bin string, local bool) {
	const base = "../examples/readme/"
	page := read(t, "learn.md")
	// Use the reader-visible blocks. An include can transform its source.
	block := func(fence, language, file string) string {
		t.Helper()
		_, tail, found := strings.Cut(page, fence+language+"\n")
		body, _, closed := strings.Cut(tail, "\n"+fence+"\n")
		if !found || !closed || body+"\n" != read(t, base+file) {
			t.Fatalf("quickstart block differs from %s", file)
		}
		return body + "\n"
	}
	source := block("```", "go", "examples/slug.go")
	template := block("````", "markdown", "README.tmpl")
	_, page, _ = strings.Cut(page, "## 3. Generate README.md")
	want := block("````", "markdown", "README.md")
	const before = `return strings.Join(strings.Fields(title), "-")`
	const after = `return strings.Join(strings.Fields(strings.ToLower(title)), "-")`
	if !strings.Contains(page, after) || !strings.Contains(want, before) {
		t.Fatal("missing quickstart example or edit")
	}

	t.Chdir(t.TempDir())
	if err := os.Mkdir("examples", 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("README.tmpl", template)
	write("examples/slug.go", source)
	// Run the optional Go example with the normal build environment. The
	// reader's Yoink invocation gets only the documented executable location.
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	goEnv := os.Environ()
	path := filepath.Dir(bin)
	exe := "yoink"
	if local {
		path = t.TempDir()
		exe = "./yoink"
		if runtime.GOOS == "windows" {
			exe = `.\yoink.exe`
		}
		data, err := os.ReadFile(bin)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(exe, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", path)
	run := func(args ...string) (string, error) {
		out, err := exec.CommandContext(t.Context(), exe, args...).CombinedOutput()
		return string(out), err
	}
	if out, err := run("-h"); err != nil || !strings.Contains(out, "Usage:") {
		t.Fatalf("help: %s (%v)", out, err)
	}
	verify := func(output, markdown string) {
		t.Helper()
		sample := exec.CommandContext(t.Context(), goTool, "run", "examples/slug.go")
		sample.Env = goEnv
		got, err := sample.CombinedOutput()
		if err != nil || string(got) != output {
			t.Fatalf("slug example: %s (%v)", got, err)
		}
		if out, err := run("-o", "README.md", "README.tmpl"); err != nil || out != "" {
			t.Fatalf("generate README: %s (%v)", out, err)
		}
		if got := read(t, "README.md"); got != markdown {
			t.Fatalf("README.md differs from the example:\n%s", got)
		}
	}
	verify("Go-Tips\n", want)

	// A similarly named function above Slug must not change the snippet.
	decoy := "func Slugify(s string) string {\n\treturn s\n}\n\n"
	write("examples/slug.go", strings.Replace(source, "func Slug(", decoy+"func Slug(", 1))
	verify("Go-Tips\n", want)
	write("examples/slug.go", strings.Replace(source, before, after, 1))
	if read(t, "README.md") != want {
		t.Fatal("README changed before regeneration")
	}
	verify("go-tips\n", strings.Replace(want, before, after, 1))

	// A moved template changes the include base, not the output directory.
	if err := os.Mkdir("templates", 0755); err != nil {
		t.Fatal(err)
	}
	const moved = "templates/README.tmpl"
	if err := os.Rename("README.tmpl", moved); err != nil {
		t.Fatal(err)
	}
	write("README.md", "old\n")
	out, err := run("-o", "README.md", moved)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(filepath.ToSlash(out), "templates/examples/slug.go") || read(t, "README.md") != "old\n" {
		t.Fatalf("missing include: %s (%v)", out, err)
	}
	retitle := func(s string) string { return strings.Replace(s, "# Page titles", "# Lowercase page titles", 1) }
	write(moved, retitle(strings.Replace(template, "examples/slug.go", "../examples/slug.go", 1)))
	if out, err := run("-o", "README.md", moved); err != nil || out != "" || read(t, "README.md") != retitle(strings.Replace(want, before, after, 1)) {
		t.Fatalf("repair after move: %s (%v)", out, err)
	}
}

// Copy the input files so the reader's edits are safe to rehearse.
func checkSonnet(t *testing.T, bin, cookbook string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	source := func(name string) string { return read(t, name+".txt") }
	for _, name := range []string{"sonnet", "quatrains", "couplet", "excerpt", "stanzas", "remix"} {
		write(name+".txt", source(name))
	}
	run := func(want string, args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), bin, args...)
		cmd.Dir = dir
		if got, err := cmd.CombinedOutput(); err != nil || string(got) != want {
			t.Fatalf("%v: %v\ngot %s\nwant %s", args, err, got, want)
		}
	}
	run(source("complete"), "sonnet.txt")
	run(source("selected"), "excerpt.txt")
	// Only the common source changes. The poem and reading sheet retain
	// their individual titles and different selections.
	modernize := func(text string) string {
		t.Helper()
		if strings.Count(text, "dimm'd") != 1 {
			t.Fatal("expected one occurrence of the shared spelling")
		}
		return strings.Replace(text, "dimm'd", "dimmed", 1)
	}
	write("quatrains.txt", modernize(source("quatrains")))
	run(modernize(source("complete")), "sonnet.txt")
	run(modernize(source("selected")), "excerpt.txt")
	write("quatrains.txt", source("quatrains"))

	write("excerpt.txt", strings.Replace(source("excerpt"), "6,9", "1,4", 1))
	first, _, _ := strings.Cut(source("quatrains"), "\n\n")
	run("From Sonnet 18\n\n"+first+"\n", "excerpt.txt")
	run(source("remixed"), "remix.txt")
	run("", "-o", "published.txt", "sonnet.txt")
	if read(t, filepath.Join(dir, "published.txt")) != source("complete") {
		t.Fatal("wrong saved poem")
	}
	write("sonnet.txt", strings.Replace(source("sonnet"), "Sonnet 18", "Reading 1", 1))
	run("", "-o", "published.txt", "sonnet.txt")
	if read(t, filepath.Join(dir, "published.txt")) != strings.Replace(source("complete"), "Sonnet 18", "Reading 1", 1) {
		t.Fatal("title edit did not reach the output")
	}
	marked := source("stanzas")
	_, part, ok := strings.Cut(marked, "#START stanza-2 OMIT")
	lines, _, end := strings.Cut(part, "#END stanza-2 OMIT")
	if !ok || !end || !strings.Contains(cookbook, "#START stanza-2 OMIT"+lines+"#END stanza-2 OMIT") {
		t.Fatal("stanza excerpt differs from source")
	}
	write("stanzas.txt", strings.ReplaceAll(marked, "stanza-2 OMIT", "stanza-2"))
	run(strings.Replace(source("remixed"), lines, "\n#START stanza-2"+lines+"#END stanza-2\n", 1), "remix.txt")
}

func TestRegionMarkers(t *testing.T) {
	src := read(t, "../testdata/guide/settings.go")
	_, body, ok := strings.Cut(src, "// START workers OMIT")
	snippet := strings.TrimSpace("// START workers OMIT" + body)
	if !ok || !strings.Contains(read(t, "cookbook.md"), snippet) {
		t.Fatal("worker excerpt differs from the cookbook")
	}
	dir := t.TempDir()
	visible := strings.ReplaceAll(snippet, " OMIT", "")
	if err := os.WriteFile(filepath.Join(dir, "settings.go"), []byte(visible), 0600); err != nil {
		t.Fatal(err)
	}
	command, _, _ := strings.Cut(read(t, "../testdata/guide/regions.txt"), "\n")
	got, err := yoink.Parse(t.Context(), strings.NewReader(command), filepath.Join(dir, "regions.txt"))
	if err != nil || got != visible {
		t.Fatalf("expected full comment lines, got %q, %v", got, err)
	}
}

func TestFailurePaths(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "loop"), []byte(".yoink loop\n"), 0600); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		opts yoink.Options
		want error
	}{
		{"cycle", t.Context(), yoink.Options{MaxDepth: -1}, yoink.ErrCycle},
		{"budget", t.Context(), yoink.Options{MaxDepth: 2, MaxOperations: 1}, yoink.ErrLimitExceeded},
		{"cancellation", canceled, yoink.Options{MaxDepth: 2}, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := yoink.ParseWithOptions(tc.ctx, strings.NewReader("start\n.yoink loop"), filepath.Join(dir, "root"), tc.opts)
			if result != "" || !errors.Is(err, tc.want) {
				t.Fatalf("got %q, %v", result, err)
			}
			if tc.want == yoink.ErrLimitExceeded {
				var limit *yoink.LimitError
				if !errors.As(err, &limit) || limit.Resource != "operations" || limit.Limit != 1 {
					t.Fatal(err)
				}
			}
		})
	}
}

type guideTransport struct{}

func (guideTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r := &http.Response{Request: req, Header: make(http.Header), StatusCode: 200}
	var body string
	const poems = "https://raw.githubusercontent.com/tedla-brandsema/examples/09ac204cfe3066571ed3d2cc659c1a87a1ba9caf/yoink/1_local/data/"
	switch req.URL.String() {
	case poems + "sonnet-18-quatrains.txt", poems + "sonnet-18-rhyming-couplet.txt":
		file := "quatrains.txt"
		if strings.HasSuffix(req.URL.Path, "couplet.txt") {
			file = "couplet.txt"
		}
		data, err := os.ReadFile(filepath.Join("../examples/sonnet", file))
		if err != nil {
			return nil, err
		}
		body = string(data)
	case "https://docs.example.invalid/latest":
		r.StatusCode = 302
		r.Header.Set("Location", "/v2/section.txt")
	case "https://docs.example.invalid/v2/section.txt":
		body = ".yoink detail.txt"
	case "https://docs.example.invalid/v2/detail.txt":
		body = "Remote detail."
	default:
		return nil, fmt.Errorf("unexpected URL %s", req.URL)
	}
	r.Body = io.NopCloser(strings.NewReader(body))
	return r, nil
}

func TestRemoteSection(t *testing.T) {
	old := http.DefaultClient
	defer func() { http.DefaultClient = old }()
	http.DefaultClient = &http.Client{Transport: guideTransport{}}
	const remote = "../examples/sonnet/remote.txt"
	poem := read(t, remote)
	const local = ".yoink quatrains.txt"
	lines := strings.Split(poem, "\n")
	if len(lines) < 6 || !strings.HasPrefix(lines[3], ".yoink https://") || !strings.HasPrefix(lines[5], ".yoink https://") {
		t.Fatal("expected two remote includes")
	}
	for _, input := range []string{poem, strings.Replace(poem, lines[3], local, 1)} {
		text, err := yoink.Parse(t.Context(), strings.NewReader(input), remote)
		if err != nil || text+"\n" != read(t, "../examples/sonnet/complete.txt") {
			t.Fatalf("remote poem: %q, %v", text, err)
		}
	}
	const name = "../testdata/guide/mixed.txt"
	src := strings.NewReader(read(t, name))
	got, err := yoink.ParseWithOptions(t.Context(), src, name, yoink.Options{MaxDepth: 2})
	if err != nil || got != "Faster imports.\nRemote detail." {
		t.Fatalf("got %q, %v", got, err)
	}
}

var punctuation = regexp.MustCompile("[^a-z0-9 -]")

func headingID(title string) string {
	return strings.ReplaceAll(punctuation.ReplaceAllString(strings.ToLower(title), ""), " ", "-")
}

// The project uses relative inline Markdown links and simple heading anchors.
func TestLocalLinks(t *testing.T) {
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := filepath.Glob(filepath.Join(root, "*.md"))
	if err != nil || len(pages) == 0 {
		t.Fatal("no documentation pages")
	}
	link := regexp.MustCompile(`\]\(([^ )]+)\)`)
	heading := regexp.MustCompile(`(?m)^#+ (.+)$`)
	seen := map[string]bool{}
	remote := map[string]bool{}
	count := 0
	for _, page := range append(pages, filepath.Join(root, "..", "README.md")) {
		for _, m := range link.FindAllStringSubmatch(read(t, page), -1) {
			if strings.Contains(m[1], "://") {
				remote[m[1]] = true
				continue
			}
			path, anchor, _ := strings.Cut(m[1], "#")
			if path == "" {
				path = page
			} else {
				path = filepath.Join(filepath.Dir(page), path)
			}
			count++
			seen[path] = true
			if _, err := os.Stat(path); err != nil {
				t.Errorf("%s: %v", page, err)
				continue
			}
			if anchor == "" {
				continue
			}
			found := false
			for _, h := range heading.FindAllStringSubmatch(read(t, path), -1) {
				if headingID(h[1]) == anchor {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s: unknown anchor %s", page, m[1])
			}
		}
	}
	for _, page := range pages {
		if !seen[page] {
			t.Errorf("unlinked page %s", page)
		}
	}
	t.Logf("%d relative links across %d pages including README", count, len(pages)+1)
	const raw = "https://raw.githubusercontent.com/tedla-brandsema/yoink/77155ce3fe1f3deb0a595e158ef2dfd0624431c0/"
	for name, src := range exampleFiles {
		if !remote[raw+src] {
			t.Errorf("missing GitHub source for %s", name)
		}
	}

	for _, file := range []string{"assets/architecture.svg", "assets/composition.svg", "assets/depth.svg", "assets/paths.svg"} {
		if !seen[filepath.Join(root, file)] {
			t.Errorf("unlinked diagram %s", file)
		}
	}
	entries, err := os.ReadDir("assets")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		file := filepath.Join("assets", entry.Name())
		if !entry.Type().IsRegular() || filepath.Ext(file) != ".svg" {
			t.Errorf("unexpected %s: keep examples in examples/ or testdata/", file)
			continue
		}
		if !seen[filepath.Join(root, file)] {
			t.Errorf("unused diagram %s", file)
		}
		var svg struct {
			XMLName xml.Name `xml:"svg"`
			Title   string   `xml:"title"`
			ViewBox string   `xml:"viewBox,attr"`
		}
		if err := xml.Unmarshal([]byte(read(t, file)), &svg); err != nil || svg.Title == "" || svg.ViewBox == "" {
			t.Errorf("invalid diagram %s: %v", file, err)
		}
	}
}

// Map each path in the reader's working directory to its canonical source.
// The guides rename standalone Go programs and preserve relative include paths.
var exampleFiles = map[string]string{
	"sonnet.txt":           "examples/sonnet/sonnet.txt",
	"quatrains.txt":        "examples/sonnet/quatrains.txt",
	"couplet.txt":          "examples/sonnet/couplet.txt",
	"complete.txt":         "examples/sonnet/complete.txt",
	"remote.txt":           "examples/sonnet/remote.txt",
	"excerpt.txt":          "examples/sonnet/excerpt.txt",
	"selected.txt":         "examples/sonnet/selected.txt",
	"stanzas.txt":          "examples/sonnet/stanzas.txt",
	"remix.txt":            "examples/sonnet/remix.txt",
	"remixed.txt":          "examples/sonnet/remixed.txt",
	"sonnet.go":            "examples/sonnet/main.go",
	"compose.go":           "examples/compose/main.go",
	"commands.go":          "examples/commands/main.go",
	"welcome.txt":          "examples/commands/welcome.txt",
	"commands.txt":         "testdata/guide/commands.txt",
	"report.txt":           "testdata/guide/report.txt",
	"parts/changes.txt":    "testdata/guide/parts/changes.txt",
	"log.txt":              "testdata/guide/log.txt",
	"regions.txt":          "testdata/guide/regions.txt",
	"settings.go":          "testdata/guide/settings.go",
	"grand-vision.md":      "testdata/recursive/grand-vision.md",
	"stage-1.md":           "testdata/recursive/stage-1.md",
	"sections/overview.md": "testdata/recursive/sections/overview.md",
	"knowledge/economy.md": "testdata/recursive/knowledge/economy.md",
	"expected.md":          "testdata/recursive/expected.md",
}

// Rehearse the instructions offline. Build the reader's folder only for the test.
func saveExamples(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range exampleFiles {
		dst := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(read(t, filepath.Join("..", src))), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
