package dom

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

//go:embed test/index.html
var idxHTML string

func Test_RenderNode(t *testing.T) {
	r := strings.NewReader(idxHTML)
	n, err := html.Parse(r)
	if err != nil {
		t.Error(err)
	}

	o, err := RenderNode(n)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(o)
}

func Test_InnerHTML(t *testing.T) {
	tests := []struct{ doc, want string }{
		{"<div a=b>x &amp; <i>y</i></div>", "x &amp; <i>y</i>"},
		{"<div></div>", ""},
		{"<script a=b>1 < 2</script>", "1 < 2"},
		{"<pre>\n\na</pre>", "\na"},
		{"<plaintext>a<b>", "a<b>"},
		{"<br>", ""},
	}
	for _, tt := range tests {
		n := parseBody(t, "<p></p>"+tt.doc).LastChild
		got, err := InnerHTML(n)
		if err != nil || got != tt.want {
			t.Errorf("%s: got %q, %v, want %q", tt.doc, got, err, tt.want)
		}
	}

	doc, _ := html.Parse(strings.NewReader("a"))
	if got, err := InnerHTML(doc); err != nil || got != "<html><head></head><body>a</body></html>" {
		t.Errorf("document: got %q, %v", got, err)
	}
	if got, err := InnerHTML(nil); err != nil || got != "" {
		t.Errorf("nil: got %q, %v", got, err)
	}
}

func Test_SetInnerHTML(t *testing.T) {
	// Hand-built nodes have no DataAtom, which html.ParseFragment rejects.
	for _, n := range []*html.Node{elem("div"), NewElement("div")} {
		n.AppendChild(NewText("old"))
		if err := SetInnerHTML(n, "a<i>b</i><tr>"); err != nil {
			t.Fatal(err)
		}
		assertRender(t, n, "<div>a<i>b</i></div>")
	}

	tr := NewElement("tr")
	if err := SetInnerHTML(tr, "<td>a"); err != nil {
		t.Fatal(err)
	}
	assertRender(t, tr, "<tr><td>a</td></tr>")

	head := NewElement("head")
	if err := SetInnerHTML(head, "<title>a</title>b<p>c"); err != nil {
		t.Fatal(err)
	}
	assertRender(t, head, "<head><title>a</title>b<p>c</p></head>")

	for _, n := range []*html.Node{nil, elem("br"), NewText("a"), {Type: html.DocumentNode}} {
		if err := SetInnerHTML(n, "a"); err == nil {
			t.Errorf("no error for %+v", n)
		}
	}
}

// Setting an element's inner HTML to what it already is must change nothing.
func Test_InnerHTML_roundTrip(t *testing.T) {
	for _, doc := range []string{
		idxHTML,
		"<table><tr><td>a</table><select><option>a</select><pre>\n\na</pre>",
		"<p></p><script>1 < 2</script><style>a > b</style><textarea>\n\n&lt;</textarea>",
		"<svg><style>&lt;a&gt;</style><linearGradient/><foreignObject><p>a</p></foreignObject></svg>",
	} {
		body := parseBody(t, doc)
		want, err := RenderNode(body)
		if err != nil {
			t.Fatal(err)
		}
		var elems []*html.Node
		for n := range body.Descendants() {
			if n.Type == html.ElementNode && canHaveChildren(n) {
				elems = append(elems, n)
			}
		}
		slices.Reverse(elems) // inner ones first, as setting replaces descendants
		for _, n := range elems {
			inner, err := InnerHTML(n)
			if err != nil {
				t.Fatal(err)
			}
			if err := SetInnerHTML(n, inner); err != nil {
				t.Fatal(err)
			}
			if got, _ := RenderNode(body); got != want {
				t.Fatalf("<%s> with inner %q:\ngot  %s\nwant %s", n.Data, inner, got, want)
			}
		}
	}
}
