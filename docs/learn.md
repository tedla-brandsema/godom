# Learn by editing a navigation menu

Mark the link to Docs as active and change its label to **Docs & API**.
Leave the Home placeholder and the nested Help link alone.

From the repository root, run `go run ./examples/navigation`. To try it in
your own module, [install godom](../README.md#install) and save the complete
[program](../examples/navigation/main.go) as `main.go`. It works with v0.2.1.

## Choose the link

![Home lacks href. Docs has href and a nav parent. Help has a span parent.](assets/selector.svg)

Read `nav > a[href]` from the right. First check whether the candidate is an
anchor with an `href` attribute. Then check whether its immediate parent is
a `nav`. The value of `href` can be empty. This rule assumes there is exactly
one qualifying link, so the program checks that assumption before editing.

## Run the program

<!-- navigation -->
```go
package main

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"github.com/tedla-brandsema/godom/webdom"
)

const menu = `<nav><a>Home</a><a href="/docs">Docs</a><span><a href="/help">Help</a></span></nav>`

func main() {
	doc, err := webdom.Parse(strings.NewReader(menu))
	if err != nil {
		log.Fatal(err)
	}

	links := dom.FindNodes(doc.HTMLNode(), css.MustCompile("nav > a[href]"))
	if len(links) != 1 {
		log.Fatalf("expected one direct link, got %d", len(links))
	}
	link := webdom.AsElement(links[0])
	if err := link.ClassList().Add("active"); err != nil {
		log.Fatal(err)
	}
	dom.SetText(links[0], "Docs & API")

	result, err := doc.Body().InnerHTML()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```
<!-- end -->

## Check the result

<!-- result -->
```text
<nav><a>Home</a><a href="/docs" class="active">Docs &amp; API</a><span><a href="/help">Help</a></span></nav>
```
<!-- end -->

`Body().InnerHTML()` prints the menu without the document wrapper.
The class and the label changed through two different APIs. Both edits
appear in the [same tree](architecture.md#one-tree-two-apis). The ampersand
in the text becomes `&amp;` when rendered.

## Try changing the rule

Replace `>` with a space to get `nav a[href]`. Docs and Help now qualify.
Remove `[href]` from the original selector instead and you get Home and Docs.
In either case the program stops before editing. Run
`go test -v ./examples/navigation` on the original code to check all three
match sets and the exact rendered output.

[Overview](index.md) · [More recipes](cookbook.md)
