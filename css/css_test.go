package css

import (
	"strings"
	"testing"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

func parse(t testing.TB, s string) *html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// ids returns the ids of nodes, separated by spaces.
func ids(nodes []*html.Node) string {
	var s []string
	for _, n := range nodes {
		id, _ := dom.Attr(n, "id")
		s = append(s, id)
	}
	return strings.Join(s, " ")
}

const page = `<body id="body"><nav id="nav"><ul id="ul">` +
	`<li id="l1" class="item first"><a id="a1" class="x" href="/one" lang="en-US">1</a></li> text ` +
	`<li id="l2" class="item"><a id="a2" href="https://example.com/two.PDF" rel="NoFollow external">2</a></li>` +
	`<li id="l3" class="item last"><b id="b1"><a id="a3" title="">3</a></b></li>` +
	`</ul></nav><p id="p1"></p><!--c--><p id="p2" class="x"></p><p id="1.a é"></p>` +
	`<svg id="svg" viewBox="0 0 1 1" type="A"></svg></body>`

func Test_Compile(t *testing.T) {
	tests := []struct{ selector, want string }{
		{"li", "l1 l2 l3"},
		{"LI", "l1 l2 l3"},
		{"#a2", "a2"},
		{".x", "a1 p2"},
		{"a.x", "a1"},
		{".item.last", "l3"},
		{"ul *", "l1 a1 l2 a2 l3 b1 a3"},
		{"ul*", "error"},

		{"nav a", "a1 a2 a3"},
		{"li > a", "a1 a2"},
		{"li>a", "a1 a2"},
		{"li + li", "l2 l3"},
		{"li ~ .last", "l3"},
		{"nav + p", "p1"},
		{"nav ~ p", "p1 p2 1.a é"},
		{"nav > ul li > b a", "a3"},
		{"ul > a", ""},
		{"a1, p", "p1 p2 1.a é"},
		{" #p2 , #a1 ", "a1 p2"}, // document order

		{"[title]", "a3"},
		{"[title='']", "a3"},
		{"[class=item]", "l2"},
		{`[ class = "item last" ]`, "l3"},
		{"[class~=item]", "l1 l2 l3"},
		{"[class~='']", ""},
		{"[lang|=en]", "a1"},
		{"[lang|=e]", ""},
		{"[href^=https]", "a2"},
		{"[href$='.pdf']", ""},
		{"[href$='.pdf' i]", "a2"},
		{"[href*=o]", "a1 a2"},
		{"[href*='']", ""},
		{"[HREF='/one']", "a1"},
		{"[rel~=nofollow]", "a2"}, // HTML ignores the case of rel
		{"[rel~=nofollow s]", ""},
		{`[rel~=nofollow \53 ]`, ""}, // an escaped S
		{"svg[viewBox]", "svg"},
		{"svg[viewbox]", ""},
		{"svg[type=a]", ""}, // but SVG doesn't ignore the case of type

		{"li:first-child", "l1"},
		{"li:last-child", "l3"},
		{"li:nth-child(2)", "l2"},
		{"li:nth-child(odd)", "l1 l3"},
		{"li:nth-child( EVEN )", "l2"},
		{"li:nth-child(n + 2)", "l2 l3"},
		{"li:nth-child(-n+2)", "l1 l2"},
		{"li:nth-child(2n-1)", "l1 l3"},
		{"li:nth-child(0n+3)", "l3"},
		{"li:nth-child(-1)", ""},
		{"li:not(.first)", "l2 l3"},
		{"li:not(.first, .last)", "l2"},
		{"a:not(li > a)", "a3"},
		{"a:not(:not(.x))", "a1"},

		{`#\31 \.a\ é`, "1.a é"},
		{`#\000031\.a\20\e9`, "1.a é"},
		{`[id="1\.a \
é"]`, "1.a é"},
	}
	doc := parse(t, page)
	for _, tt := range tests {
		t.Run(tt.selector, func(t *testing.T) {
			got := "error"
			if match, err := Compile(tt.selector); err == nil {
				got = ids(dom.FindNodes(doc, match))
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_Compile_invalid(t *testing.T) {
	for _, s := range []string{
		"", " ", ",", "a,", ",a", "a,,b", ">a", "a >", "a > > b", "a + ~ b",
		"#", "#1", ".", ".1", "..a", "a..b", "-", "-1", "1a", "a)", "a!", `a\`,
		"[", "[]", "[a", "[a=]", "[a=b", "[a=1]", "[a!=b]", "[a~b]", "[a='b]",
		"[a='b\n']", "[a=b x]", "[a=b is]", "[a=b i s]", "[a='b'", `[a='b\`, "[a b]",
		":", "::before", ":hover", ":nope(a)", ":not", ":not()", ":not(a",
		":not(a,)", ":first-child()", ":nth-child", ":nth-child()",
		":nth-child(2", ":nth-child(a)", ":nth-child(2 n)", ":nth-child(2n 1)",
		":nth-child(2n + -1)", ":nth-child(+ 2)", ":nth-child(2 of a)",
		":nth-child(99999999999999999999)", "svg|a", "*|a", "a/**/b",
	} {
		if match, err := Compile(s); err == nil || match != nil {
			t.Errorf("%q: no error", s)
		} else if !strings.HasPrefix(err.Error(), "css: invalid selector ") {
			t.Errorf("%q: unexpected error %q", s, err)
		}
	}
}

func Test_MustCompile(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	MustCompile("a[")
}

// Selectors have to work with everything in dom that takes a Matcher.
func Test_matcher(t *testing.T) {
	doc := parse(t, page)
	a := dom.FindNode(doc, MustCompile("#b1 a"))
	if got := ids([]*html.Node{a, dom.Closest(a, MustCompile("ul > li"))}); got != "a3 l3" {
		t.Errorf("got %q", got)
	}
	if got := ids(dom.FindNodes(doc, dom.MatchAll(dom.ByTag("a"), dom.Inside(MustCompile("li.item:not(.last)"))))); got != "a1 a2" {
		t.Errorf("got %q", got)
	}
	// Ancestors above the search root count.
	ul := dom.FindNode(doc, dom.ByTag("ul"))
	if got := ids(dom.FindNodes(ul, MustCompile("nav b"))); got != "b1" {
		t.Errorf("got %q", got)
	}

	all := MustCompile("*")
	if all(nil) || all(doc) || all(a.FirstChild) {
		t.Error("* matches something that is not an element")
	}
}

// A long selector on a deep tree must not try every combination of ancestors.
func Test_deep(t *testing.T) {
	n := dom.NewElement("div")
	for range 1000 {
		c := dom.NewElement("div")
		dom.AppendNodes(n, c)
		n = c
	}
	if MustCompile("p " + strings.Repeat("div ", 20) + "div")(n) {
		t.Error("matched")
	}
	if !MustCompile(strings.Repeat("div ", 20) + "div")(n) {
		t.Error("didn't match")
	}
}

func Fuzz_Compile(f *testing.F) {
	for _, s := range []string{"a > b.c#d[e~='f' i]", ":not(a, b):nth-child(2n+1)", `\31 a`, "[a='\\"} {
		f.Add(s)
	}
	doc := parse(f, page)
	f.Fuzz(func(t *testing.T, s string) {
		if match, err := Compile(s); err == nil {
			dom.FindNodes(doc, match)
		}
	})
}
