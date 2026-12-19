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
	"strings"
	"testing"

	"github.com/tedla-brandsema/yoink"
)

var update = flag.Bool("update", false, "regenerate README, lesson and cookbook from local sources")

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
		{"YOINKME.md", "../README.md", []string{guide + "expanded.txt"}},
		{"learn.tmpl", "learn.md", []string{guide + "report.txt", guide + "parts/changes.txt", guide + "flat.txt", guide + "expanded.txt", "../examples/compose/main.go"}},
		{"cookbook.tmpl", "cookbook.md", []string{
			sonnet + "quatrains.txt", sonnet + "couplet.txt", sonnet + "sonnet.txt", sonnet + "complete.txt",
			sonnet + "main.go", sonnet + "remote.txt", sonnet + "excerpt.txt", sonnet + "selected.txt",
			sonnet + "remix.txt", sonnet + "remixed.txt",
			guide + "regions.txt", guide + "settings.go /START workers/,/END workers/",
			guide + "settings.go /START retries/,/END retries/",
			"../examples/commands/welcome.txt", "../examples/commands/main.go", guide + "commands.txt",
		}},
	} {
		t.Run(p.target, func(t *testing.T) {
			name := filepath.Join("..", ".readme", p.template)
			src := read(t, name)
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

const report = "testdata/guide/report.txt"

// Keep the commands in the generated Markdown aligned with TestGuide.
// Never evaluate shell text from Markdown.
func TestGuideCommands(t *testing.T) {
	flat := "go run ./cmd/yoink " + report
	two := "go run ./cmd/yoink -depth 2 " + report
	commands := regexp.MustCompile("(?s)```sh\n(.*?)\n```")
	for page, expected := range map[string][]string{
		"../README.md": {two},
		"learn.md":     {flat, two},
		"cookbook.md": {
			"yoink sonnet.txt",
			"yoink -o published.txt sonnet.txt",
			"go run ./examples/sonnet examples/sonnet/remote.txt",
			"yoink excerpt.txt",
			"yoink remix.txt",
			"go run ./cmd/yoink testdata/guide/regions.txt",
			"go run ./cmd/yoink .readme/cookbook.tmpl",
			"go run ./examples/commands",
		},
	} {
		got := commands.FindAllStringSubmatch(read(t, page), -1)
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
}

func TestGuide(t *testing.T) {
	// Run the CLI and examples without requiring a global installation.
	t.Chdir("..")
	bin := filepath.Join(t.TempDir(), "yoink.exe")
	if out, err := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./cmd/yoink").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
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
	flat := read(t, "testdata/guide/flat.txt")
	expanded := read(t, "testdata/guide/expanded.txt")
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
	run(".yoink testdata/guide/log.txt /BEGIN/,/END/\n", "Faster imports.\n", bin)
	run(".yoink "+report+" 3\n.yoink "+report+" 1\n", read(t, "testdata/guide/reordered.txt"), bin)
	run("", "const Workers = 8\nconst Retries = 3\n", bin, "testdata/guide/regions.txt")
	dst := filepath.Join(t.TempDir(), "release.txt")
	run("", "", bin, "-depth", "all", "-o", dst, report)
	if read(t, dst) != expanded {
		t.Error("wrong output file contents")
	}
	run("", expanded, "go", "run", "./examples/compose")
	run("", read(t, "examples/sonnet/complete.txt"), "go", "run", "./examples/sonnet")
	run("", read(t, "examples/sonnet/selected.txt"), "go", "run", "./examples/sonnet", "examples/sonnet/excerpt.txt")
	checkSonnet(t, bin)
	run("", read(t, "docs/cookbook.md"), bin, ".readme/cookbook.tmpl")
	run("", read(t, "testdata/guide/commands.txt"), "go", "run", "./examples/commands")
}

// Copy the input files so the reader's edits are safe to rehearse.
func checkSonnet(t *testing.T, bin string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	source := func(name string) string { return read(t, filepath.Join("examples/sonnet", name+".txt")) }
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
	if !ok || !end || !strings.Contains(read(t, "docs/cookbook.md"), "#START stanza-2 OMIT"+lines+"#END stanza-2 OMIT") {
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
	punctuation := regexp.MustCompile("[^a-z0-9 -]")
	seen := map[string]bool{}
	count := 0
	for _, page := range append(pages, filepath.Join(root, "..", "README.md")) {
		for _, m := range link.FindAllStringSubmatch(read(t, page), -1) {
			if strings.Contains(m[1], "://") {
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
				id := punctuation.ReplaceAllString(strings.ToLower(h[1]), "")
				if strings.ReplaceAll(id, " ", "-") == anchor {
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
	for _, file := range []string{"assets/architecture.svg", "assets/composition.svg", "assets/depth.svg"} {
		if !seen[filepath.Join(root, file)] {
			t.Errorf("unlinked diagram %s", file)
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
