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

		{"li:is(.first, .last)", "l1 l3"},
		{":IS(ul, nav) > :is(li:not(.first))", "l2 l3"},
		{":is(li > b) a", "a3"},
		{"li:where(.first, .last)", "l1 l3"},
		{"p:empty", "p1 p2 1.a é"},

		{":root > body", "body"},
		{":not(:root) > nav", "nav"},
		{"a:only-child", "a1 a2 a3"},
		{"li:only-child", ""},
		{"li:nth-last-child(1)", "l3"},
		{"li:nth-last-child(n+2)", "l1 l2"},
		{"body > :first-of-type", "nav p1 svg"},
		{"body > :last-of-type", "nav 1.a é svg"},
		{"body > :only-of-type", "nav svg"},
		{"p:nth-of-type(2)", "p2"},
		{"p:nth-of-type(odd)", "p1 1.a é"},
		{"p:nth-last-of-type(-n+2)", "p2 1.a é"},

		{"li:has(b)", "l3"},
		{"li:has(> a)", "l1 l2"},
		{"li:has(b, .x)", "l1 l3"},
		{"li:not(:has(b))", "l1 l2"},
		{"li:has(+ .last)", "l2"},
		{"li:has(~ .last)", "l1 l2"},
		{"li:has(+ li + li)", "l1"},
		{"li:has(+ li > a)", "l1"},
		{"li:has(~ li a)", "l1 l2"},
		{"li:has(~ li > b > a)", "l1 l2"},
		{"ul:has(> li + li > b)", "ul"},
		{"ul:has(> li + .last)", "ul"},
		{"ul:has(nav a)", ""}, // the nav has to be inside the ul
		{"ul:has(:is(nav a))", "ul"},
		{":has(> p)", "body"},
		{"li:has(b) a", "a3"},
		{"li:empty", ""},
		{":scope", ""}, // the html element, which FindNodes finds without an id
		{":scope > body", "body"},
		{":not(:scope) > nav", "nav"},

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
		":not(a,)", ":first-child()", ":is", ":is()", ":is(a", ":is(a, :hover)",
		":where()", ":where(a, :hover)", ":has", ":has()", ":has(a", ":has(>)",
		":has(> > a)", ":has(a, )", ":has(a:has(b))", ":has(:not(:has(b)))", "> a:has(b)",
		":root()", ":only-child()", ":nth-last-child", ":nth-of-type(a)", ":nth-of-type(2 of a)",
		":empty()", ":checked()", ":scope()", ":scope(a)", ":nth-child", ":nth-child()",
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

func Test_empty(t *testing.T) {
	doc := parse(t, `<p id="1"></p><p id="2"><!--c--></p><p id="3"> </p><p id="4"><br id="br"></p>`+
		`<template id="5">a</template><template id="6"></template>`)
	dom.AppendNodes(dom.FindNode(doc, dom.ByID("1")), dom.NewText(""))
	if got := ids(dom.FindNodes(doc, MustCompile("body :empty"))); got != "1 2 br 6" {
		t.Errorf("got %q", got)
	}
}

func Test_checked(t *testing.T) {
	tests := []struct{ name, body, want string }{
		{"inputs", `<input id="1" checked><input id="2" type="CheckBox" checked><input id="3" type="radio" checked><input id="4" type="checkbox">`, "2 3"},
		{"other elements", `<p id="1" checked selected></p><svg><option id="2" selected/></svg>`, ""},
		{"first by default", `<select><option id="1"><option id="2"></select>`, "1"},
		{"selected", `<select><option id="1"><option id="2" selected></select>`, "2"},
		{"last selected", `<select><option id="1" selected><optgroup><option id="2" selected></optgroup><option id="3"></select>`, "2"},
		{"selected and disabled", `<select><option id="1" disabled selected><option id="2"></select>`, "1"},
		{"skips disabled", `<select><option id="1" disabled><optgroup disabled><option id="2"></optgroup><optgroup><option id="3"><option id="4"></optgroup></select>`, "3"},
		{"all disabled", `<select><option id="1" disabled></select>`, ""},
		{"list", `<select size="2"><option id="1"><option id="2"></select>`, ""},
		{"list with selected", `<select size="2"><option id="1" selected><option id="2" selected></select>`, "2"},
		{"size of a dropdown", `<select size="1"><option id="1"><option id="2"></select>`, "1"},
		{"multiple", `<select multiple><option id="1" selected><option id="2" selected><option id="3"></select>`, "1 2"},
		{"multiple without selected", `<select multiple><option id="1"></select>`, ""},
		{"datalist", `<datalist><option id="1" selected><option id="2"></datalist>`, "1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ids(dom.FindNodes(parse(t, tt.body), MustCompile(":checked"))); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
	if MustCompile(":checked")(dom.NewElement("option")) {
		t.Error("an option without a parent is checked")
	}
}

func Test_forms(t *testing.T) {
	doc := parse(t, `<form id="form" disabled required><input id="1"><input id="2" disabled required>
		<input id="3" type="Hidden" required><textarea id="4" required></textarea><button id="5" required></button>
		<select id="6" disabled><option id="7"><option id="8" disabled><optgroup id="9" disabled><option id="10"></optgroup></select>
		<fieldset id="11" disabled><legend id="12"><input id="13"></legend><legend><input id="14"></legend>
			<fieldset id="15"><legend><input id="16"></legend></fieldset><select id="17"><option id="18"></select></fieldset></form>`)
	for selector, want := range map[string]string{
		":disabled": "2 6 8 9 10 11 14 15 16 17",
		":enabled":  "1 3 4 5 7 13 18",
		":required": "2 4",
		":optional": "1 6 13 14 16 17",
	} {
		if got := ids(dom.FindNodes(doc, MustCompile(selector))); got != want {
			t.Errorf("%s: got %q, want %q", selector, got, want)
		}
	}
}

func Test_CompileScoped(t *testing.T) {
	doc := parse(t, page)
	ul := dom.FindNode(doc, dom.ByTag("ul"))
	tests := []struct {
		selector string
		scope    *html.Node
		want     string
	}{
		{":scope > li", ul, "l1 l2 l3"},
		{":scope > a", ul, ""},
		{":not(:scope > li) > a", ul, "a3"},
		{":is(:scope > li) > a", ul, "a1 a2"},
		{"li:first-child", ul, "l1"},
		{":scope > body > nav > ul > li", nil, "l1 l2 l3"},
		{":scope > body > nav > ul > li", doc, "l1 l2 l3"},
	}
	for _, tt := range tests {
		match, err := CompileScoped(tt.selector, tt.scope)
		if err != nil {
			t.Fatal(err)
		}
		if got := ids(dom.FindNodes(ul, match)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.selector, got, tt.want)
		}
	}
	if match, err := CompileScoped("a[", ul); match != nil || err == nil {
		t.Error("no error")
	}
	if MustCompile(":scope")(dom.NewElement("p")) {
		t.Error(":scope matches an element without a document")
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

	root := n
	for root.Parent != nil {
		root = root.Parent
	}
	if MustCompile(":has(p " + strings.Repeat("div ", 20) + "div)")(root) {
		t.Error(":has() matched")
	}
	if !MustCompile(":has(" + strings.Repeat("div ", 20) + "div)")(root) {
		t.Error(":has() didn't match")
	}
}

func Fuzz_Compile(f *testing.F) {
	for _, s := range []string{"a > b.c#d[e~='f' i]", ":not(a, b):nth-child(2n+1)", ":scope :is(a, :empty):checked",
		":has(> a ~ b c):nth-last-of-type(2):disabled", `\31 a`, "[a='\\"} {
		f.Add(s)
	}
	doc := parse(f, page)
	f.Fuzz(func(t *testing.T, s string) {
		if match, err := Compile(s); err == nil {
			dom.FindNodes(doc, match)
		}
	})
}
