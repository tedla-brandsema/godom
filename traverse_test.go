package dom

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// names describes elements by their id, or by their tag if they have none.
func names(nodes ...*html.Node) string {
	var s []string
	for _, n := range nodes {
		if n == nil {
			s = append(s, "nil")
		} else if id, ok := GetAttr(n, "id"); ok {
			s = append(s, id)
		} else {
			s = append(s, n.Data)
		}
	}
	return strings.Join(s, " ")
}

func assertNames(t *testing.T, want string, nodes ...*html.Node) {
	t.Helper()
	if got := names(nodes...); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func Test_FindNodes(t *testing.T) {
	body := parseBody(t, `<div id="1"><div id="2" class="a b"></div></div><i>div</i><!--div--><div id="3" class="b" title=""></div>`)
	tests := []struct {
		name  string
		match Matcher
		want  string
	}{
		{"tag in document order, elements only", ByTag("div"), "1 2 3"},
		{"tag ignores case", ByTag("DIV"), "1 2 3"},
		{"id", ByID("2"), "2"},
		{"class among others", ByClass("a"), "2"},
		{"class", ByClass("b"), "2 3"},
		{"attribute", ByAttr("class"), "2 3"},
		{"empty attribute", ByAttr("title"), "3"},
		{"attribute value", ByAttrVal("class", "b"), "3"},
		{"empty attribute value", ByAttrVal("title", ""), "3"},
		{"all", MatchAll(ByTag("div"), ByClass("b"), ByAttr("title")), "3"},
		{"custom", func(n *html.Node) bool { return n.Type == html.CommentNode }, "div"},
		{"none", ByTag("p"), ""},
		{"root is excluded", ByTag("body"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := FindNodes(body, tt.match)
			assertNames(t, tt.want, nodes...)

			var first *html.Node
			if len(nodes) > 0 {
				first = nodes[0]
			}
			if got := FindNode(body, tt.match); got != first {
				t.Errorf("FindNode: got %s, want %s", names(got), names(first))
			}
		})
	}

	if FindNodes(nil, ByTag("a")) != nil || FindNode(nil, ByTag("a")) != nil {
		t.Error("nil root: got a match")
	}
	if got, want := len(FindNodes(body, MatchAll())), len(slices.Collect(body.Descendants())); got != want {
		t.Errorf("MatchAll without matchers: got %d nodes, want %d", got, want)
	}
}

func Test_FindNodes_doctype(t *testing.T) {
	doc, err := html.Parse(strings.NewReader(`<!DOCTYPE html PUBLIC "x" "y">`))
	if err != nil {
		t.Fatal(err)
	}
	if got := FindNode(doc, ByAttr("public")); got != nil {
		t.Errorf("matched doctype %+v", got)
	}
	if got := FindNode(doc, ByTag("html")); got == nil || got.Type != html.ElementNode {
		t.Errorf("html element: got %+v", got)
	}
}

func Test_FindNodes_template(t *testing.T) {
	body := parseBody(t, `<p></p><template><i id="1"></i></template>`)
	assertNames(t, "1", FindNodes(body, ByTag("i"))...)
}

// Changing the tree while ranging over the result must be safe.
func Test_FindNodes_mutate(t *testing.T) {
	body := parseBody(t, "<b>1<b>2</b></b><i>3</i><b>4</b>")
	for _, n := range FindNodes(body, ByTag("b")) {
		UnwrapNode(n)
	}
	assertRender(t, body, "<body>12<i>3</i>4</body>")
}

func Test_Closest(t *testing.T) {
	body := parseBody(t, `<div id="1"><div id="2"><i id="3">a</i></div></div>`)
	i := FindNode(body, ByID("3"))
	assertNames(t, "2", Closest(i, ByTag("div")))
	assertNames(t, "3", Closest(i, ByTag("i"))) // starts with n itself
	assertNames(t, "3", Closest(i.FirstChild, ByTag("i")))
	assertNames(t, "nil", Closest(i, ByTag("p")))
	assertNames(t, "nil", Closest(nil, ByTag("p")))
}

func Test_Walk(t *testing.T) {
	body := parseBody(t, `<div id="1"><i id="2">a</i></div><script id="3">b</script><p id="4">c</p>`)
	var visited []*html.Node
	Walk(body, func(n *html.Node) bool {
		visited = append(visited, n)
		return n.Data != "script"
	})
	assertNames(t, "body 1 2 a 3 4 c", visited...)

	// Skipping the starting node's children ends the walk.
	visited = nil
	Walk(body, func(n *html.Node) bool {
		visited = append(visited, n)
		return false
	})
	assertNames(t, "body", visited...)

	Walk(nil, func(*html.Node) bool {
		t.Error("visited nil")
		return true
	})
}

func Test_elements(t *testing.T) {
	body := parseBody(t, `<p></p> a <i id="1"></i> <!--c--> <b id="2"></b> <u id="3"></u> z`)
	RemoveNode(body.FirstChild) // kept the leading text in the body
	first, last := FirstElement(body), LastElement(body)
	assertNames(t, "1", first)
	assertNames(t, "3", last)
	assertNames(t, "1 2 3", ChildElements(body)...)
	assertNames(t, "2", NextElement(first))
	assertNames(t, "2", PrevElement(last))
	assertNames(t, "nil", NextElement(last))
	assertNames(t, "nil", PrevElement(first))
	assertNames(t, "1", NextElement(body.FirstChild)) // from a text node

	assertNames(t, "nil nil", FirstElement(first), LastElement(first))
	assertNames(t, "nil nil", FirstElement(nil), LastElement(nil))
	assertNames(t, "nil nil", NextElement(nil), PrevElement(nil))
	assertNames(t, "", ChildElements(nil)...)
}
