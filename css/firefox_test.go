//go:build firefox

package css

import (
	"flag"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/internal/firefox"
	"golang.org/x/net/html"
)

var seed = flag.Uint64("seed", 1, "seed for the random selectors and pages")

// script returns the positions of the elements that match, per page and selector,
// or null if the selector is invalid.
const script = `
function run({pages, selectors}) {
	return pages.map(page => {
		const doc = new DOMParser().parseFromString(page, 'text/html');
		const position = new Map([...doc.querySelectorAll('*')].map((e, i) => [e, i]));
		return selectors.map(s => {
			try {
				return [...doc.querySelectorAll(s)].map(e => position.get(e));
			} catch {
				return null;
			}
		});
	});
}`

// Test_firefox compares random selectors on random pages with Firefox. Run it with
// go test -tags firefox ./css, and add -args -seed 2 for other random data.
func Test_firefox(t *testing.T) {
	g := generator{rand.New(rand.NewPCG(*seed, 0))}
	var in struct {
		Pages     []string `json:"pages"`
		Selectors []string `json:"selectors"`
	}
	for range 12 {
		in.Pages = append(in.Pages, "<!DOCTYPE html><body>"+g.element(4)+g.element(4)+g.form()+g.element(4))
	}
	for range 6000 {
		in.Selectors = append(in.Selectors, g.selector(2))
	}
	for range 3000 {
		in.Selectors = append(in.Selectors, g.damage(g.selector(1)))
	}

	var want [][][]int
	if err := firefox.Run(script, in, &want); err != nil {
		t.Fatal(err)
	}

	found, incomplete, forgiven, different := 0, 0, 0, 0
	for i, page := range in.Pages {
		doc := parse(t, page)
		position := make(map[*html.Node]int)
		for k, n := range dom.FindNodes(doc, MustCompile("*")) {
			position[n] = k
		}
		for j, s := range in.Selectors {
			want := want[i][j]
			match, err := Compile(s)
			if err != nil {
				if want == nil {
					continue
				}
				// A known difference: browsers complete these.
				if strings.HasSuffix(err.Error(), " at the end") {
					incomplete++
					continue
				}
				// Another one: browsers skip invalid selectors inside :is() and :where().
				plain := strings.ReplaceAll(s, `\`, "") // :i\s() is the same as :is()
				if strings.Contains(plain, ":is(") || strings.Contains(plain, ":where(") {
					forgiven++
					continue
				}
			}
			got := []int{}
			if err == nil {
				for _, n := range dom.FindNodes(doc, match) {
					got = append(got, position[n])
				}
			}
			if err != nil || want == nil || !slices.Equal(got, want) {
				if different++; different <= 5 {
					t.Errorf("%q on %s:\ngot     %v, %v\nfirefox %v", s, page, got, err, want)
				}
				continue
			}
			if len(got) > 0 {
				found++
			}
		}
	}
	t.Logf("seed %d: compared %d selectors on %d pages, %d with matches, %d incomplete, %d invalid in :is() or :where(), %d different",
		*seed, len(in.Selectors), len(in.Pages), found, incomplete, forgiven, different)
	if found == 0 {
		t.Error("no selector matched anything")
	}
}

type generator struct{ *rand.Rand }

func (g generator) pick(s ...string) string { return s[g.IntN(len(s))] }

// oneIn reports true once in n times.
func (g generator) oneIn(n int) bool { return g.IntN(n) == 0 }

func (g generator) element(depth int) string {
	tag := g.pick("div", "span", "b", "i", "section")
	s := "<" + tag
	if g.oneIn(3) {
		s += ` id="` + g.pick("x", "y", "Z") + `"`
	}
	if g.oneIn(2) {
		s += ` class="` + g.pick("a", "b", "a b", "b  c", "A", " c\ta ") + `"`
	}
	if g.oneIn(3) {
		s += ` title="` + g.pick("", "foo", "foo-bar", "Foo bar", "bar foo") + `"`
	}
	if g.oneIn(4) {
		s += ` lang="` + g.pick("en", "EN-us", "nl") + `"`
	}
	s += ">"
	s += g.pick("", "", " ", "<!--c-->")
	if depth > 0 {
		for range g.IntN(4) {
			s += g.element(depth-1) + g.pick("", " ", "t", "<!--c-->")
		}
	}
	if g.oneIn(8) {
		s += `<svg viewBox="0" lang="EN"><linearGradient class="a"/></svg>`
	}
	return s + "</" + tag + ">"
}

// form returns form controls for :checked, :disabled and :required. There is only one radio button, as a
// group of them is a known difference.
func (g generator) form() string {
	options := func() string {
		var s string
		for range g.IntN(4) {
			s += "<option" + g.pick("", "", " selected") + g.pick("", "", " disabled") + ">o</option>"
		}
		return s
	}
	s := `<input type="radio"` + g.pick("", " checked") + ">"
	for range 8 {
		s += "<fieldset" + g.pick("", "", " disabled") + ">" + g.pick("", "<legend><button>b</button></legend>") +
			g.pick("", "<legend><input><fieldset><input></fieldset></legend>") + "<textarea" + g.state() + "></textarea>"
		s += `<input type="` + g.pick("", "checkbox", "CHECKBOX", "text", "hidden", "range", "color", "submit",
			"image", "reset", "button", "date", "file", "number", "nope") + `"` + g.pick("", " checked") + g.state() + ">"
		s += "<button" + g.state() + ">b</button><output" + g.state() + "></output>"
		s += "<select" + g.state() + g.pick("", "", " multiple") + g.pick("", "", ` size="0"`, ` size="1"`, ` size="3"`) + ">" +
			options() + "<optgroup" + g.pick("", " disabled") + ">" + options() + "</optgroup>" + options() + "</select>"
		s += g.pick("", "</fieldset>")
	}
	return s + "<datalist>" + options() + "</datalist>"
}

func (g generator) state() string {
	return g.pick("", "", " disabled") + g.pick("", "", " required")
}

func (g generator) selector(depth int) string {
	var s strings.Builder
	for i := range 1 + g.IntN(4) {
		if i > 0 {
			s.WriteString(g.pick(" ", " > ", ">", " + ", "+", " ~ ", "~", "  ", ", ", ","))
		}
		c := g.pick("", "*", "div", "span", "SPAN", "b", "i", "svg", "linearGradient", "section", "option", "input")
		for range g.IntN(3) {
			c += g.simple(depth)
		}
		if c == "" {
			c = g.simple(depth)
		}
		s.WriteString(c)
	}
	return s.String()
}

func (g generator) simple(depth int) string {
	switch g.IntN(8) {
	case 0:
		return "#" + g.pick("x", "y", "Z", "z", `\78`, "1")
	case 1, 2:
		return "." + g.pick("a", "b", "c", "A", `\61 `)
	case 3:
		return "[" + g.pick("title", "TITLE", "lang", "class", "viewBox", "viewbox") + "]"
	case 4:
		return "[" + g.pick("title", "lang", "class", " lang ") +
			g.pick("=", "~=", "|=", "^=", "$=", "*=") +
			g.pick(`""`, "foo", `"foo"`, "'Foo bar'", "en", "EN", "a", "bar", "' '") +
			g.pick("", " i", " s", "i") + "]"
	case 5:
		return g.pick(":first-child", ":last-child", g.pick(":nth-child(", ":nth-last-child(",
			":nth-of-type(", ":nth-last-of-type(")+g.pick(
			"odd", "even", "n", "-n+2", "2n+1", "3n - 1", "2", "0", "-2n+5", "+3", "n+2", "2n+ 1",
			"2n +1", "2n 1", "+ 2", "- n", "n-1", "-n-1", "+n", "1n+0", "--n", "2N+1")+")")
	}
	if g.oneIn(2) {
		return g.pick(":empty", ":checked", ":scope", ":EMPTY", ":root", ":only-child", ":first-of-type",
			":last-of-type", ":only-of-type", ":disabled", ":enabled", ":required", ":optional")
	}
	if depth > 0 && g.oneIn(2) {
		return ":has(" + g.pick("", ">", "> ", "+", "~ ") + g.selector(depth-1) + ")"
	}
	if depth > 0 {
		return g.pick(":not(", ":is(", ":where(") + g.selector(depth-1) + ")"
	}
	return ".a"
}

// damage removes, doubles or inserts a character, which often makes a selector
// invalid.
func (g generator) damage(s string) string {
	i := g.IntN(len(s))
	switch g.IntN(3) {
	case 0:
		return s[:i] + s[i+1:]
	case 1:
		return s[:i] + s[i:i+1] + s[i:]
	}
	return s[:i] + g.pick(" ", ">", ",", "-", "1", "(", ")", "]", "#", ".", `\`, "*", "\n") + s[i:]
}
