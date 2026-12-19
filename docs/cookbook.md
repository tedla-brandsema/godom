# Cookbook

[Find a recipe](#find-an-example) for selecting links, reorganizing a
page or adding markup to an existing document.

## Introduction

An HTML edit often depends on what surrounds the target. A table needs
a new parent so it can scroll independently. A badge needs to sit
after a link so clicking it doesn't follow the link. Moving a list
item should carry its contents along and leave just one copy.

The first four examples use only `dom` and the HTML parser. The others
show when an optional CSS selector or a browser-style method makes a
rule easier to express. You can start with any recipe.

### Prerequisites

You'll need Go 1.26 or newer, a plain-text editor and internet access
for the initial downloads. The programs use HTML strings in memory.
They print results without visiting any of the links.

1. [Open a terminal in a new folder](learn.md#prepare-a-working-folder)
   and [add godom v0.2.1](learn.md#add-godom-to-your-program). Stop
   when you see `go.mod` and `go.sum`. Use a fresh folder per recipe
   to keep earlier edits.
2. Copy the complete Go program from your chosen recipe into your editor
   and save it as `main.go` beside `go.mod`. Check the folder with
   `pwd` and the filename with `ls`. If the editor added `.txt`,
   rename `main.go.txt` to `main.go`.
3. Run `go run main.go` in that folder. After a change, save and repeat
   that command. If Go can't find the module, reopen the terminal in
   the folder containing `go.mod` and `main.go`.

<!-- recipes -->
## Find an example

1. [Mark external links](#mark-external-links)
2. [Reorder a list](#reorder-a-list)
3. [Give a table a scrolling container](#give-a-table-a-scrolling-container)
4. [Count only the outer list items](#count-only-the-outer-list-items)
5. [Exclude external links](#exclude-external-links)
6. [Add a badge after a link](#add-a-badge-after-a-link)
7. [Choose a direct link](#choose-a-direct-link)
<!-- /recipes -->

---

**Example 1 of 7**

## Mark external links

Suppose your publishing system writes internal links as paths like
`/about` and every external link starts with `https://`. That convention
gives you a way to tell readers which links will take them off the site. Add a visible label after each external link so
it remains useful even without styling.

[Prepare a module](#prerequisites), save this as `main.go` and run
`go run main.go`. `ByTag` limits the candidates to anchors. A second
matcher, `external`, applies the site's URL convention.

<!-- external -->
```go
package main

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

func main() {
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
}
```
<!-- end -->

<!-- external-output -->
```text
<p>See <a href="https://go.dev" class="external">Go</a> (external) and <a href="/about">about</a>.</p>
```
<!-- end -->

The Go link gains both a class and a label. The about link stays as
it was. `InsertAfter` puts the label outside the anchor so it isn't
part of the clickable text.

Replace `href="/about"` with `href="https://example.org/about"` and
run again. Now both links get labels. If this were the site at
`example.org`, the second label would be wrong. For a site that uses
absolute links internally, resolve each URL against the page URL and
compare hosts before marking it.

---

**Example 2 of 7**

## Reorder a list

A ranked list has three entries. You want to promote the last one and
keep the content it already has. Moving its node keeps its children
attached and avoids leaving a duplicate at the old position.

[Prepare a module](#prerequisites), save this as `main.go` and run
`go run main.go`. The arguments to `MoveNode` are the destination
parent, the node to move and the child it should precede.

<!-- move -->
```go
package main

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

func main() {
	list := dom.FirstElement(parse(`<ul><li>1</li><li>2</li><li>3</li></ul>`))

	// Move the last item to the front.
	fmt.Println(dom.MoveNode(list, list.LastChild, list.FirstChild))
	printHTML(list)

	// Moving the list into one of its own items would create a cycle.
	fmt.Println(dom.MoveNode(list.FirstChild, list, nil))
}
```
<!-- end -->

<!-- move-output -->
```text
true
<li>3</li><li>1</li><li>2</li>
false
```
<!-- end -->

The first move succeeds. The middle line is the list's inner HTML,
with 3 first and each item present once. The last call tries to put
the list inside its own first item. That would make the list its own
ancestor, so godom returns `false` before detaching anything.

Add `printHTML(list)` after that last call and run again. The same
three items should print in the same order. If your source contains
whitespace between tags, use `dom.FirstElement(list)` and
`dom.LastElement(list)` to skip text nodes.

---

**Example 3 of 7**

## Give a table a scrolling container

A wide table can make a whole page scroll sideways. If your stylesheet
already gives `.scroll` an `overflow-x` value of `auto`, you need a
container around the table to keep scrolling local to that part of
the page.

[Prepare a module](#prerequisites), save this as `main.go` and run
`go run main.go`. The input uses an empty table so you can see exactly
where the new parent goes.

<!-- wrap -->
```go
package main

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

func main() {
	body := parse(`<table></table>`)
	wrapper := dom.NewElement("div")
	dom.SetAttr(wrapper, "class", "scroll")
	if !dom.WrapNode(dom.FindNode(body, dom.ByTag("table")), wrapper) {
		log.Fatal("could not wrap the table")
	}
	printHTML(body)
}
```
<!-- end -->

<!-- wrap-output -->
```text
<div class="scroll"><table></table></div>
```
<!-- end -->

`WrapNode` puts the new div in the table's old position, then moves
the original table inside. The program supplies the markup. Applying
the CSS is the browser's job.

Replace `<table></table>` with `<table><caption>Sales</caption></table>`.
Run again. The caption stays inside the table and the div still surrounds
the table. See [wrapping and replacing nodes](reference.md#changing-nodes)
for the conditions that can prevent a move.

---

**Example 4 of 7**

## Count only the outer list items

A table of contents has two chapters and one subsection under the
first chapter. Counting every `li` would report three chapters.
A chapter has the outer list as its immediate parent, so start with
that list's children.

[Prepare a module](#prerequisites), save this as `main.go` and run
`go run main.go`. The program prints the number of direct list items
and the number at any depth.

<!-- children -->
```go
package main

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

func main() {
	list := dom.FirstElement(parse(`<ul><li>1<ul><li>1.1</li></ul></li><li>2</li></ul>`))
	isItem := dom.ByTag("li")
	count := 0
	for _, child := range dom.ChildElements(list) {
		if isItem(child) {
			count++
		}
	}
	fmt.Println(count, "of", len(dom.FindNodes(list, isItem)))
}
```
<!-- end -->

<!-- children-output -->
```text
2 of 3
```
<!-- end -->

`ChildElements` stops after one level. `FindNodes` also visits the
nested item. Replace `<li>1.1</li>` with
`<li>1.1</li><li>1.2</li>` and run again. The result should be
`2 of 4`. Only the second count grows.

This program works on v0.2.1. The [development version](reference.md#unreleased-on-main)
also lets you express the same condition with `:scope > li`. In a checkout
that includes [the scoped selector example](../css/example_test.go),
run `go test -v ./css -run '^ExampleCompileScoped$'` from the repository
root to check its `2 of 3` result.

---

**Example 5 of 7**

## Exclude external links

You want the names of internal menu entries for a site index.
The author has already marked external entries with a class. A query
for every unmarked link would pick up unrelated links elsewhere on
the page.

[Prepare a module](#prerequisites), save this as `main.go` and run
`go run main.go`. The optional `css` package turns a selector into
a matcher you can pass directly to `dom.FindNodes`.

<!-- exclude -->
```go
package main

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"golang.org/x/net/html"
)

func main() {
	doc, err := html.Parse(strings.NewReader(
		`<nav><a href="/">Home</a><a class="external" href="https://go.dev">Go</a></nav><a href="/x">Other</a>`))
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range dom.FindNodes(doc, css.MustCompile("nav > a:not(.external)")) {
		fmt.Println(dom.Text(a))
	}
}
```
<!-- end -->

<!-- exclude-output -->
```text
Home
```
<!-- end -->

`nav > a` limits the search to anchors directly under a menu.
`:not(.external)` excludes the Go link. Other has no class, but it
sits outside the menu.

Change the selector to `a:not(.external)` and run again. You should
now see Home and Other on separate lines. For a selector supplied
by someone else, use [Compile](reference.md#css-selectors) so you
can handle a syntax error.

---

**Example 6 of 7**

## Add a badge after a link

You want to call attention to a new page without making the word
“new” part of its link. Adding a child to the anchor would enlarge
the clickable area. Insert the badge as the anchor's next sibling.

[Prepare a module](#prerequisites), save this as `main.go` and run
`go run main.go`. This version uses only the `webdom` import from
godom. Its methods follow familiar browser names.

<!-- badge -->
```go
package main

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/tedla-brandsema/godom/webdom"
)

func main() {
	doc, err := webdom.Parse(strings.NewReader(`<nav><a href="/">Home</a></nav>`))
	if err != nil {
		log.Fatal(err)
	}
	link, err := doc.QuerySelector("nav > a")
	if err != nil {
		log.Fatal(err) // invalid selector
	}

	if link == nil {
		log.Fatal("missing menu link")
	}

	badge := doc.CreateElement("b")
	err = errors.Join(
		link.ClassList().Add("active"),
		badge.SetTextContent("new"),
		link.After(badge),
	)
	if err != nil {
		log.Fatal(err)
	}

	s, err := doc.Body().InnerHTML()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s)
}
```
<!-- end -->

<!-- badge-output -->
```text
<nav><a href="/" class="active">Home</a><b>new</b></nav>
```
<!-- end -->

The anchor closes before the badge starts. The program checks for a
selector error and then for a missing element. To see the difference,
change `nav > a` to `nav > button` and run again. That's a valid query,
but the menu has no button. The program stops with `missing menu link`.
Restore `nav > a` to add the badge again.

---

**Example 7 of 7**

## Choose a direct link

A menu contains a Home placeholder, a Docs link and a Help link inside
a separate group. Only the main entry with a destination should get
the active style and the new label **Docs & API**. Using every link
under the menu would also change Help.

![Home has no href. Docs is the only anchor with href directly under nav. Help is nested inside a span.](assets/selector.svg)

Read `nav > a[href]` from the right. The anchor must have an `href`
attribute, and its immediate parent must be `nav`. An empty `href`
still counts as present.

[Prepare a module](#prerequisites). Right-click [main.go](https://raw.githubusercontent.com/tedla-brandsema/godom/d6c31de4f93127f513b1d9945161c55eab4c5051/examples/navigation/main.go)
and choose **Save Link As**, or copy the program below. Save it as
`main.go` beside `go.mod` and run `go run main.go`.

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

<!-- navigation-output -->
```text
<nav><a>Home</a><a href="/docs" class="active">Docs &amp; API</a><span><a href="/help">Help</a></span></nav>
```
<!-- end -->

The program uses `css` to choose the anchor, `webdom` to add a class
and `dom` to set its text. Both edits reach the [same node](architecture.md#one-tree-two-apis).
Rendering turns the ampersand in the label into `&amp;`.

Change the selector to `nav a[href]` and run again. Docs and Help
now qualify. The program stops with `expected one direct link, got 2`
before making either edit. Try `nav > a` instead. This time Home and
Docs qualify. Restore `nav > a[href]` to repeat the first result.
