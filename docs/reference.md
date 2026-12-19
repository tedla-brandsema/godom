# Reference

| Package | Import path | API |
| --- | --- | --- |
| dom | `github.com/tedla-brandsema/godom` | [Go documentation](https://pkg.go.dev/github.com/tedla-brandsema/godom) |
| css | `github.com/tedla-brandsema/godom/css` | [Go documentation](https://pkg.go.dev/github.com/tedla-brandsema/godom/css) |
| webdom | `github.com/tedla-brandsema/godom/webdom` | [Go documentation](https://pkg.go.dev/github.com/tedla-brandsema/godom/webdom) |

`dom.RenderNode(n)` renders the node and its descendants to a string.
A nil node renders as an empty string.

The root functions accept nil nodes. Parsing and rendering can return
errors. Operations such as `MoveNode` report success with a boolean.
Removing an absent node is a no-op. Check for nil before calling methods
through `webdom`.

## Finding nodes

| Function | What it does |
| --- | --- |
| `FindNode(root, match)` | Returns the first match inside `root`, in document order |
| `FindNodes(root, match)` | Returns all matches inside `root`, in document order |
| `Closest(n, match)` | Returns the nearest match going up, starting with `n` itself |
| `Walk(n, visit)` | Visits `n` and its descendants, skipping a node's children if `visit` returns `false` |
| `ChildElements(n)` | Returns `n`'s children, without text and comments |
| `FirstElement(n)`, `LastElement(n)` | Return `n`'s first or last child element |
| `NextElement(n)`, `PrevElement(n)` | Return the nearest sibling element after or before `n` |

Collect matches with `FindNodes` before moving or removing nodes.
A `Walk` visitor may skip a subtree by returning false, but must leave
the current node in place. `MatchAll` stops at the first false predicate.
Put inexpensive checks first.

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

## CSS selectors

`css.Compile` returns a matcher and an error. Check the error before searching.
An unsupported selector such as `a:hover` fails to compile. A valid selector
can find zero nodes. `css.MustCompile` panics on a compilation error.

### Available in v0.2.1

- Elements, IDs and classes such as `a`, `*`, `#main` and `.external`
- Attributes `[a]`, `[a=v]`, `[a~=v]`, `[a|=v]`, `[a^=v]`, `[a$=v]` and `[a*=v]`
  with optional comparison flags `i` and `s`
- Descendants `A B`, children `A > B`, adjacent siblings `A + B`,
  subsequent siblings `A ~ B` and lists `A, B`
- `:not()`, `:first-child`, `:last-child` and `:nth-child()`

### Unreleased on main

- Logic with `:is()`, `:where()` and `:has()`
- Position with `:root`, `:scope`, `:empty`, `:only-child`, `:nth-last-child()`,
  `:first-of-type`, `:last-of-type`, `:only-of-type`, `:nth-of-type()` and `:nth-last-of-type()`
- Form state with `:checked`, `:disabled`, `:enabled`, `:required` and `:optional`

`css.Compile` uses the root element for `:scope`. Use [css.CompileScoped](cookbook.md#count-only-the-outer-list-items)
to choose a different element. Form state comes from the HTML. For example,
two radio buttons in a group with the `checked` attribute both match `:checked`.
See [package notes](../css/css.go) for differences from browsers.

### Good to know

Searches with `dom` include the contents of `template` elements, also when using
selectors from `css`. Those with `webdom` don't, as in the browser.

To visit every child, ancestor or descendant, use the `ChildNodes`, `Ancestors`
and `Descendants` methods of `html.Node`.

## Changing nodes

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

### Untrusted input

This package does not sanitize. Text and attribute values are escaped when
rendered, but that doesn't make every value safe: a link can still point to a
`javascript:` URL, and text inside `script` and `style` elements is not escaped.
`SetInnerHTML` adds whatever markup it is given, including scripts.
If you handle untrusted input, sanitize the rendered output.

## webdom

Where the browser throws an exception, methods return an error. Only
`CreateElement` panics instead, if the name is invalid. If nothing is found, methods
return nil, and calling a method on nil panics. Every method that differs from its
counterpart in the browser says so in its documentation.

Result slices keep their original membership. The nodes in them can
still change. A document query skips template contents. Methods such as
`ParentElement` and `Matches` can still follow the underlying tree.
See [how traversal and matching interact](architecture.md#who-decides-what-matches).

Elements are `*html.Node` under another name. `HTMLNode` and `AsElement` convert
between the two, so `webdom` can be combined with the rest of this module.

[Overview](index.md) · [Architecture](architecture.md)
