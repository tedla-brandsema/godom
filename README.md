# godom

Helpers for working with HTML node trees from
[`golang.org/x/net/html`](https://pkg.go.dev/golang.org/x/net/html).

| Package | Import path | Use it for |
| --- | --- | --- |
| `dom` | `github.com/tedla-brandsema/godom` | Finding, changing, creating and rendering nodes, in Go style |
| `css` | `github.com/tedla-brandsema/godom/css` | Finding nodes with [CSS selectors](#css-selectors), together with `dom` |
| `webdom` | `github.com/tedla-brandsema/godom/webdom` | The DOM as you know it [from JavaScript](#for-those-who-know-the-dom-from-javascript), with its types and method names |

## Install

```sh
go get github.com/tedla-brandsema/godom
```

## Usage

The package is named `dom`. `RenderNode` renders a node and its descendants to
a string:

```go
package main

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

func main() {
	doc, err := html.Parse(strings.NewReader("<p>Hello</p>"))
	if err != nil {
		log.Fatal(err)
	}

	s, err := dom.RenderNode(doc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s)
	// <html><head></head><body><p>Hello</p></body></html>
}
```

A nil node renders as an empty string.

### Finding nodes

| Function | What it does |
| --- | --- |
| `FindNode(root, match)` | Returns the first match inside `root`, in document order |
| `FindNodes(root, match)` | Returns all matches inside `root`, in document order |
| `Closest(n, match)` | Returns the nearest match going up, starting with `n` itself |
| `Walk(n, visit)` | Visits `n` and its descendants, skipping a node's children if `visit` returns `false` |
| `ChildElements(n)` | Returns `n`'s children, without text and comments |
| `FirstElement(n)`, `LastElement(n)` | Return `n`'s first or last child element |
| `NextElement(n)`, `PrevElement(n)` | Return the nearest sibling element after or before `n` |

A `Matcher` is a `func(*html.Node) bool`, so you can write your own. These are
included: `ByTag(tag)`, `ByID(id)`, `ByClass(class)`, `ByAttr(name)`,
`ByAttrVal(name, val)`, `MatchAll(matchers...)` and `Inside(match)`, which
matches nodes that have a matching ancestor.

```go
// every link inside a nav
links := dom.FindNodes(doc, dom.MatchAll(dom.ByTag("a"), dom.Inside(dom.ByTag("nav"))))
for _, a := range links {
	dom.AddClass(a, "link")
}
```

### CSS selectors

The `css` package compiles selectors to matchers, so they work with every
function that takes a `Matcher`:

```go
import "github.com/tedla-brandsema/godom/css"

links := dom.FindNodes(doc, css.MustCompile("nav > a.external[href]"))
```

Use `Compile` instead of `MustCompile` to get an error rather than a panic if the
selector is invalid. Supported are tags, `*`, `#id`, `.class`, all `[attr]`
forms, the combinators (space, `>`, `+` and `~`), lists with commas, and
these pseudo-classes:

- **Logic:** `:is()`, `:where()`, `:not()` and `:has()`
- **Position:** `:root`, `:scope`, `:empty`, `:first-child`, `:last-child`,
  `:only-child`, `:nth-child()`, `:nth-last-child()`, `:first-of-type`,
  `:last-of-type`, `:only-of-type`, `:nth-of-type()` and `:nth-last-of-type()`
- **Forms:** `:checked`, `:disabled`, `:enabled`, `:required` and `:optional`

Anything else, such as `:hover`, is an error.

`:scope` is the root element, unless you choose another one with `CompileScoped`.
That way you can find the direct children of an element:

```go
match, err := css.CompileScoped(":scope > li", list)
```

### Good to know

Searches with `dom` include the contents of `template` elements, also when using
selectors from `css`. Those with `webdom` don't, as in the browser.

To visit every child, ancestor or descendant, use the `ChildNodes`, `Ancestors`
and `Descendants` methods of `html.Node`.

### Changing nodes

The base functions:

| Function | What it does |
| --- | --- |
| `MoveNode(parent, n, before)` | Moves `n` into `parent`, before the given child, or to the end if `before` is nil |
| `Contains(ancestor, n)` | Reports whether `n` is `ancestor` or inside it |
| `RemoveNode(n)` | Detaches `n` from its parent |
| `RemoveChildren(n)` | Detaches all of `n`'s children |
| `Text(n)` | Returns the text of `n` and its descendants |
| `SetText(n, text)` | Replaces `n`'s children with text |
| `InnerHTML(n)` | Renders `n`'s children |
| `SetInnerHTML(n, s)` | Parses `s` and replaces `n`'s children with the result |
| `NewElement(tag)` | Creates an element |
| `NewText(text)` | Creates a text node |
| `CloneShallow(n)` | Copies `n` without its children |
| `CloneDeep(n)` | Copies `n` and its descendants |
| `Attr(n, name)` | Returns an attribute's value and whether it is present |
| `SetAttr(n, name, val)` | Sets an attribute, adding it if it is missing |
| `RemoveAttr(n, name)` | Removes an attribute |

Convenience functions, built from the base functions:

| Function | What it does |
| --- | --- |
| `InsertBefore(n, ref)` | Moves `n` to directly before `ref` |
| `InsertAfter(n, ref)` | Moves `n` to directly after `ref` |
| `PrependNodes(dst, nodes...)` | Moves nodes to the start of `dst` |
| `AppendNodes(dst, nodes...)` | Moves nodes to the end of `dst` |
| `MoveChildren(dst, src)` | Moves all of `src`'s children to the end of `dst` |
| `ReplaceNode(oldNode, newNode)` | Puts `newNode` in `oldNode`'s place |
| `WrapNode(n, wrapper)` | Puts `wrapper` in `n`'s place, with `n` inside it |
| `UnwrapNode(n)` | Replaces `n` with its children |
| `HasClass(n, class)` | Reports whether `n` has a class |
| `AddClass(n, names...)` | Adds classes `n` doesn't have yet |
| `RemoveClass(n, names...)` | Removes classes |

Nodes that are already in a tree are moved, so there is no need to detach them
first. Functions that can refuse a change, such as moving a node into itself,
return `false` when they do and leave the tree as it was. `AppendNodes` and
`PrependNodes` skip the nodes they can't move and still move the others.

For example, with `p` being the paragraph in `<p>Hello</p>`:

```go
dom.SetText(p, "1 < 2")
dom.SetAttr(p, "class", "note")
dom.WrapNode(p, dom.NewElement("div"))
// <div><p class="note">1 &lt; 2</p></div>
```

### Untrusted input

This package does not sanitize. Text and attribute values are escaped when
rendered, but that doesn't make every value safe: a link can still point to a
`javascript:` URL, and text inside `script` and `style` elements is not escaped.
`SetInnerHTML` adds whatever markup it is given, including scripts.
If you handle untrusted input, sanitize the rendered output.

## For those who know the DOM from JavaScript

The `webdom` package has types and methods named after those in the browser:

```go
import "github.com/tedla-brandsema/godom/webdom"

// error handling is left out here
doc, err := webdom.Parse(strings.NewReader(`<nav><a href="/">Home</a></nav>`))
link, err := doc.QuerySelector("nav > a")
link.ClassList().Add("active")
badge := doc.CreateElement("b")
badge.SetTextContent("new")
link.After(badge)
// <nav><a href="/" class="active">Home</a><b>new</b></nav>
```

Where the browser throws an exception, methods return an error. Only
`CreateElement` panics instead, if the name is invalid. If nothing is found, methods
return nil, and calling a method on nil panics. Every method that differs from its
counterpart in the browser says so in its documentation.

Elements are `*html.Node` under another name. `HTMLNode` and `AsElement` convert
between the two, so `webdom` can be combined with the rest of this module.

## Development

```sh
go test ./...                                # tests
go test -run '^$' -bench . -benchmem ./...   # benchmarks
go test -tags firefox ./css ./webdom         # comparison with a real browser
```

The last one needs Firefox. It runs random selectors and method calls in both
this module and Firefox, and compares the results. Add `-args -seed 2` for other
random data.

## License

[MIT](LICENSE)
