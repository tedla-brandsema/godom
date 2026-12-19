package docs_test

import (
	"encoding/xml"
	"flag"
	"fmt"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "refresh embedded godom examples")

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Let go/doc assemble the complete program, including imports and helpers.
// Only repository Go sources are executed. Markdown is output, never input to go run.
func example(t *testing.T, path, name string) (string, string) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, path, nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	for _, ex := range doc.Examples(f) {
		if ex.Name != name || ex.Output == "" {
			continue
		}
		var source string
		if filepath.Base(path) == "main_test.go" {
			source = read(t, filepath.Join(filepath.Dir(path), "main.go"))
		} else {
			if ex.Play == nil {
				t.Fatalf("%s: Example%s is not runnable", path, name)
			}
			var buf strings.Builder
			if err := format.Node(&buf, fs, ex.Play); err != nil {
				t.Fatal(err)
			}
			source = buf.String()
		}
		main := filepath.Join(t.TempDir(), "main.go")
		if err := os.WriteFile(main, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := exec.Command("go", "run", main).CombinedOutput()
		if err != nil || string(got) != ex.Output {
			t.Fatalf("%s Example%s: got %q (%v), want %q", path, name, got, err, ex.Output)
		}
		return "go\n" + strings.TrimSpace(source), "text\n" + strings.TrimSuffix(ex.Output, "\n")
	}
	t.Fatalf("%s: missing Example%s with expected output", path, name)
	return "", ""
}

func TestPublishedExamples(t *testing.T) {
	render, rendered := example(t, "../examples/render/main_test.go", "")
	current, result := example(t, "../examples/current/main_test.go", "")
	recipes := map[string]string{}
	cookbook := read(t, "cookbook.md")
	for _, recipe := range []struct{ heading, id, path, name string }{
		{"Mark external links", "external", "../example_test.go", ""},
		{"Reorder a list", "move", "../example_test.go", "MoveNode"},
		{"Give a table a scrolling container", "wrap", "../example_test.go", "WrapNode"},
		{"Count only the outer list items", "children", "../example_test.go", "ChildElements"},
		{"Exclude external links", "exclude", "../css/example_test.go", ""},
		{"Add a badge after a link", "badge", "../webdom/example_test.go", ""},
		{"Choose a direct link", "navigation", "../examples/navigation/main_test.go", ""},
	} {
		_, rest, found := strings.Cut(cookbook, "\n## "+recipe.heading+"\n")
		section, _, _ := strings.Cut(rest, "\n## ")
		code, output := recipe.id, recipe.id+"-output"
		if !found || !strings.Contains(section, "<!-- "+code+" -->") || !strings.Contains(section, "<!-- "+output+" -->") {
			t.Fatalf("%s: missing or misplaced example blocks", recipe.heading)
		}
		recipes[code], recipes[output] = example(t, recipe.path, recipe.name)
	}
	pages := map[string]map[string]string{
		"../README.md": {"render": render, "rendered": rendered},
		"learn.md":     {"current": current, "current-result": result},
		"cookbook.md":  recipes,
	}

	for page, blocks := range pages {
		src := read(t, page)
		want := src
		if page == "cookbook.md" {
			want = numberRecipes(t, src)
		}
		for id, code := range blocks {
			start := "<!-- " + id + " -->\n"
			before, tail, ok := strings.Cut(want, start)
			if !ok {
				t.Fatalf("%s: missing %s", page, id)
			}
			old, after, ok := strings.Cut(tail, "<!-- end -->")
			if !ok || strings.Contains(old, "<!-- ") {
				t.Fatalf("%s: unclosed %s", page, id)
			}
			want = before + start + "```" + code + "\n```\n<!-- end -->" + after
		}
		if strings.Count(want, "<!-- end -->") != len(blocks) || strings.Count(want, "\n```go\n")+strings.Count(want, "\n```text\n") != len(blocks) {
			t.Fatalf("%s: unexpected blocks", page)
		}
		if want != src {
			if !*update {
				t.Errorf("%s is stale, run go test ./docs -run TestPublishedExamples -update", page)
				continue
			}
			if err := os.WriteFile(page, []byte(want), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func numberRecipes(t *testing.T, src string) string {
	t.Helper()
	intro, rest, ok := strings.Cut(src, "<!-- recipes -->")
	_, rest, end := strings.Cut(rest, "<!-- /recipes -->")
	if !ok || !end {
		t.Fatal("missing cookbook contents marker")
	}
	number := regexp.MustCompile("(?m)^---\n\n[*][*]Example [0-9]+ of [0-9]+[*][*]\n\n")
	rest = number.ReplaceAllString(rest, "")
	recipes := strings.Split(rest, "\n## ")
	if len(recipes) < 2 || strings.TrimSpace(recipes[0]) != "" {
		t.Fatal("expected recipe headings")
	}
	recipes = recipes[1:]
	var out strings.Builder
	out.WriteString(intro + "<!-- recipes -->\n## Find an example\n\n")
	for i, recipe := range recipes {
		title, _, _ := strings.Cut(recipe, "\n")
		fmt.Fprintf(&out, "%d. [%s](#%s)\n", i+1, title, headingID(title))
	}
	out.WriteString("<!-- /recipes -->")
	for i, recipe := range recipes {
		fmt.Fprintf(&out, "\n\n---\n\n**Example %d of %d**\n\n## %s", i+1, len(recipes), strings.TrimSpace(recipe))
	}
	return out.String() + "\n"
}

func headingID(title string) string {
	return strings.ReplaceAll(regexp.MustCompile("[^a-z0-9 -]").ReplaceAllString(strings.ToLower(title), ""), " ", "-")
}

func TestProgramDownloads(t *testing.T) {
	const base = "https://raw.githubusercontent.com/tedla-brandsema/godom/d6c31de4f93127f513b1d9945161c55eab4c5051/examples/"
	for page, name := range map[string]string{"../README.md": "render", "cookbook.md": "navigation"} {
		if strings.Count(read(t, page), "[main.go]("+base+name+"/main.go)") != 1 {
			t.Errorf("%s: expected one pinned download for %s", page, name)
		}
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
	for _, file := range []string{"assets/packages.svg", "assets/move.svg", "assets/selector.svg", "assets/mutation.svg"} {
		if !seen[filepath.Join(root, file)] {
			t.Errorf("unlinked diagram %s", file)
		}
		var svg struct {
			XMLName     xml.Name `xml:"svg"`
			Title       string   `xml:"title"`
			Description string   `xml:"desc"`
			ViewBox     string   `xml:"viewBox,attr"`
			Role        string   `xml:"role,attr"`
			LabelledBy  string   `xml:"aria-labelledby,attr"`
		}
		if err := xml.Unmarshal([]byte(read(t, file)), &svg); err != nil || svg.Description == "" || svg.Title == "" || svg.ViewBox == "" ||
			svg.Role != "img" || svg.LabelledBy != "title description" {
			t.Errorf("invalid diagram %s: %v", file, err)
		}
	}
}
