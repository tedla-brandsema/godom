package dom_test

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// parse returns the body of an HTML document.
func parse(s string) *html.Node {
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		log.Fatal(err)
	}
	return dom.FindNode(doc, dom.ByTag("body"))
}

func printHTML(n *html.Node) {
	s, err := dom.InnerHTML(n)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s)
}

func Example() {
	body := parse(`<p>See <a href="https://go.dev">Go</a> and <a href="/about">about</a>.</p>`)

	external := func(n *html.Node) bool {
		href, _ := dom.Attr(n, "href")
		return strings.HasPrefix(href, "https://")
	}
	for _, a := range dom.FindNodes(body, dom.MatchAll(dom.ByTag("a"), external)) {
		dom.AddClass(a, "external")
		dom.InsertAfter(dom.NewText(" (external)"), a)
	}

	printHTML(body)
	// Output: <p>See <a href="https://go.dev" class="external">Go</a> (external) and <a href="/about">about</a>.</p>
}

func ExampleChildElements() {
	list := dom.FirstElement(parse(`<ul><li>1<ul><li>1.1</li></ul></li><li>2</li></ul>`))
	isItem := dom.ByTag("li")
	count := 0
	for _, child := range dom.ChildElements(list) {
		if isItem(child) {
			count++
		}
	}
	fmt.Println(count, "of", len(dom.FindNodes(list, isItem)))
	// Output: 2 of 3
}

func ExampleInside() {
	body := parse(`<nav><a>Home</a></nav><p><a>Other</a></p>`)
	for _, a := range dom.FindNodes(body, dom.MatchAll(dom.ByTag("a"), dom.Inside(dom.ByTag("nav")))) {
		fmt.Println(dom.Text(a))
	}
	// Output: Home
}

func ExampleWalk() {
	body := parse(`<p>Visible</p><script>hidden()</script><p>text</p>`)
	dom.Walk(body, func(n *html.Node) bool {
		if n.Type == html.TextNode {
			fmt.Println(n.Data)
		}
		return n.Data != "script" // skip what's inside
	})
	// Output:
	// Visible
	// text
}

func ExampleMoveNode() {
	list := dom.FirstElement(parse(`<ul><li>1</li><li>2</li><li>3</li></ul>`))

	// Move the last item to the front.
	fmt.Println(dom.MoveNode(list, list.LastChild, list.FirstChild))
	printHTML(list)

	// Moving the list into one of its own items would create a cycle.
	fmt.Println(dom.MoveNode(list.FirstChild, list, nil))
	// Output:
	// true
	// <li>3</li><li>1</li><li>2</li>
	// false
}

func ExampleUnwrapNode() {
	body := parse(`<p>Some <span>plain <b>text</b></span></p>`)
	for _, span := range dom.FindNodes(body, dom.ByTag("span")) {
		dom.UnwrapNode(span)
	}
	printHTML(body)
	// Output: <p>Some plain <b>text</b></p>
}

func ExampleWrapNode() {
	body := parse(`<table></table>`)
	wrapper := dom.NewElement("div")
	dom.SetAttr(wrapper, "class", "scroll")
	if !dom.WrapNode(dom.FindNode(body, dom.ByTag("table")), wrapper) {
		log.Fatal("could not wrap the table")
	}
	printHTML(body)
	// Output: <div class="scroll"><table></table></div>
}
