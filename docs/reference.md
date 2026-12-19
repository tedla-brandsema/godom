# API reference

Choose where to search, what to match and how to change the result.
The root package works directly with `*html.Node`. CSS selectors and
browser-style methods are optional.

## Packages and versions

[Install godom](learn.md#add-godom-to-your-program) once. All three
packages ship in the same Go module. The package links below give full
signatures for v0.2.1, the version used by the [Quickstart](learn.md)
and [cookbook](cookbook.md).

| Package | Import path | Use it for |
| --- | --- | --- |
| [dom](https://pkg.go.dev/github.com/tedla-brandsema/godom@v0.2.1) | `github.com/tedla-brandsema/godom` | Go matchers, traversal, edits and rendering |
| [css](https://pkg.go.dev/github.com/tedla-brandsema/godom@v0.2.1/css) | `github.com/tedla-brandsema/godom/css` | Turning a selector into a reusable `dom.Matcher` |
| [webdom](https://pkg.go.dev/github.com/tedla-brandsema/godom@v0.2.1/webdom) | `github.com/tedla-brandsema/godom/webdom` | Document, element and text methods familiar from the browser |

If you already have a tree, pass it directly to `dom`. To start from
an `io.Reader`, `html.Parse(r)` from `golang.org/x/net/html` returns
`(*html.Node, error)`. Alternatively, `webdom.Parse(r)` returns
`(*webdom.Document, error)`. Both parse HTML in memory.

## Finding nodes

The calls below belong to `dom`. A descendant can be any number of
levels down. A child is exactly one level down.

| Call | Candidates and result |
| --- | --- |
| `FindNode(root, match)` | First matching descendant in document order or `nil`. Excludes `root`. |
| `FindNodes(root, match)` | Slice of matching descendants in document order. Excludes `root`. Check `len` before indexing. |
| `Closest(n, match)` | Start at `n` and follow parents. Return the nearest match or `nil`. |
| `Walk(n, visit)` | Visit `n` and its descendants. Returning `false` skips that node's children and allows other branches to continue. |
| `ChildElements(n)` | Direct element children in order. Skip text and comments. |
| `FirstElement(n)` and `LastElement(n)` | First or last element child, or `nil`. |
| `NextElement(n)` and `PrevElement(n)` | Nearest element sibling in the given direction, or `nil`. |

Collect matches with `FindNodes` before moving or removing nodes.
A `Walk` visitor must leave the current node in place. To iterate over
all node types and break early, use the `ChildNodes`, `Ancestors` or
`Descendants` iterator on a non-nil `html.Node`.

### Matchers

A `dom.Matcher` is a `func(*html.Node) bool`. Pass a Go function of
your own or combine the helpers below.

| Matcher | Condition |
| --- | --- |
| `ByTag(tag)` | Element name matches, ignoring case. |
| `ByID(id)` and `ByClass(class)` | Exact ID or a single class among the classes on the element. |
| `ByAttr(name)` | The attribute is present, even if its value is empty. |
| `ByAttrVal(name, value)` | The attribute is present and the value matches exactly. No URL resolution takes place. |
| `MatchAll(rules...)` | Try in order and stop at the first failure. With no arguments every node matches. |
| `Inside(match)` | An ancestor matches. Start at the parent and include ancestors above the search root. |

This fragment selects every anchor inside a menu. Put cheap checks
before searches through the ancestors.

```go
match := dom.MatchAll(dom.ByTag("a"), dom.Inside(dom.ByTag("nav")))
links := dom.FindNodes(doc, match)
```

For an immediate parent requirement, use a custom matcher or a
[child selector](cookbook.md#choose-a-direct-link).

## CSS selectors

`css.Compile(selector)` returns `(dom.Matcher, error)`. Handle the error
before searching. A valid selector may return no matches, while
`a:hover` produces a compilation error. `css.MustCompile(selector)`
panics on an invalid selector. Reserve it for fixed selectors you test
with your program.

A compiled matcher can be reused across documents and goroutines.
Coordinate edits to any tree another goroutine is reading.
The selector support below also applies to `webdom` queries.

### Available in v0.2.1

- Elements, IDs and classes such as `a`, `*`, `#main` and `.external`
- Attributes `[a]`, `[a=v]`, `[a~=v]`, `[a|=v]`, `[a^=v]`, `[a$=v]` and `[a*=v]`
  with optional comparison flags `i` and `s`
- Descendants `A B`, children `A > B`, adjacent siblings `A + B`,
  subsequent siblings `A ~ B` and lists `A, B`
- `:not()`, `:first-child`, `:last-child` and `:nth-child()`

### Unreleased on main

The [development version](../CHANGELOG.md#unreleased) adds these
features beyond v0.2.1.

- Logic with `:is()`, `:where()` and `:has()`
- Position with `:root`, `:scope`, `:empty`, `:only-child`, `:nth-last-child()`,
  `:first-of-type`, `:last-of-type`, `:only-of-type`, `:nth-of-type()` and `:nth-last-of-type()`
- Form state with `:checked`, `:disabled`, `:enabled`, `:required` and `:optional`

On this version, `css.CompileScoped(selector, scope)` sets the element
that `:scope` matches. `css.Compile` and a nil or non-element scope use
the document's root element. On v0.2.1 use [ChildElements](cookbook.md#count-only-the-outer-list-items)
to select direct children without `:scope`.

Form state comes from the markup. Two radio buttons in a group with
the `checked` attribute both match `:checked`. An invalid selector
inside `:is()` or `:where()` causes a compilation error. See the
[selector implementation notes](../css/css.go) for browser differences.

### Good to know

Searches with `dom` visit the contents of `template` elements even when
using a CSS matcher. A `webdom` document query skips those contents.
[Traversal and matching](architecture.md#who-decides-what-matches)
determine different parts of the result.

## Changing nodes

The operations below are in `dom`. They take pointers to existing nodes.
An attached node moves when inserted somewhere else. Use `CloneDeep`
first to keep an independent copy. The root functions accept nil node
arguments. Check the return value to see whether an edit succeeded.

| Call | Effect |
| --- | --- |
| `NewElement(tag)` and `NewText(text)` | Create detached nodes. Element names are lowercased without further validation. |
| `CloneShallow(n)` and `CloneDeep(n)` | Copy the node and its attributes. Only the deep copy includes descendants. |
| `Contains(ancestor, n)` | True when `n` is the ancestor itself or a descendant of it. |
| `MoveNode(parent, n, before)` | Insert `n` before a child of `parent`. A nil `before` appends. |
| `InsertBefore(n, ref)` and `InsertAfter(n, ref)` | Move `n` alongside `ref` under its parent. |
| `PrependNodes(dst, nodes...)` and `AppendNodes(dst, nodes...)` | Move nodes in the given order to the start or end of `dst`. |
| `MoveChildren(dst, src)` | Move all children of `src` to the end of `dst`. |
| `ReplaceNode(oldNode, newNode)` | Put `newNode` in the old node's place and detach the old node. |
| `WrapNode(n, wrapper)` | Put `wrapper` in the old position and make `n` its last child. |
| `UnwrapNode(n)` | Replace `n` with its children in order. An empty node disappears. |
| `RemoveNode(n)` and `RemoveChildren(n)` | Detach the node or all its children. No return value. Removing a detached node does nothing. |

`MoveNode` returns `false` without detaching anything if a move would
create a cycle, the destination can't hold children, or a non-nil
insertion point is the moving node or isn't a child of the destination.
The [list recipe](cookbook.md#reorder-a-list) shows a refused move.

**Bulk moves can be partial.** `AppendNodes` and `PrependNodes` return
`false` if any move fails. They still move eligible nodes.
`MoveChildren` checks the source and destination before moving any
children.

### Attributes and classes

Attribute names are case-sensitive in `dom`. The parser lowercases
ordinary HTML attribute names.

| Call | Result |
| --- | --- |
| `Attr(n, name)` | Return `(value, present)`. Use the boolean to distinguish a missing attribute from an empty one. |
| `SetAttr(n, name, value)` | Add or replace the attribute. Return `false` for an invalid name or a non-element. |
| `RemoveAttr(n, name)` | Remove the attribute if present. |
| `HasClass(n, class)` | Test membership of one class. |
| `AddClass(n, names...)` | Add missing classes. Return `false` for a non-element. |
| `RemoveClass(n, names...)` | Remove the specified classes. |

`dom.AddClass` and `dom.RemoveClass` accept several space-separated
names in one string. `webdom.ClassList` takes separate tokens.

## Text and HTML

| Call | Result |
| --- | --- |
| `dom.Text(n)` | Concatenate descendant text, including script and style contents. For a text or comment node itself, return its data. |
| `dom.SetText(n, text)` | Replace the children of an element with literal text. An empty string clears it. For a text or comment node, change its data. Return `false` if refused. |
| `dom.RenderNode(n)` | Return `(string, error)` for the node and its descendants. |
| `dom.InnerHTML(n)` | Return `(string, error)` for the contents, without the outer element. |
| `dom.SetInnerHTML(n, s)` | Parse a fragment in the element's context. Replace the children on success. On error leave them unchanged. |

Rendering a nil node yields an empty string and no error. To keep
nested markup, change only the relevant text node. Calling `SetText`
on its parent would remove the other children too. See [the rendering
example](../README.md#usage) for the difference between stored text and
escaped output.

### Untrusted input

godom does not sanitize HTML. `SetInnerHTML` can insert scripts. The
renderer escapes text in ordinary paragraphs and escapes attribute
values, but a link can still contain a `javascript:` URL. Elements
such as `script` and `style` use raw text. Use trusted tag names,
validate destinations and sanitize untrusted markup before serving it.

## webdom

Use `webdom.Parse` for browser-style methods, or convert an existing
node with `AsDocument`, `AsElement` or `AsText`. Conversion returns
nil for a missing node or the wrong type. `HTMLNode()` gives you the
original pointer. Check for nil before calling a method.

| Task | Methods and behavior |
| --- | --- |
| Navigate a document | `DocumentElement()`, `Head()`, `Body()` and `GetElementByID(id)` return elements or nil. `Title()` and `SetTitle(title)` work with the page title. |
| Select | `QuerySelector(s)` returns the first matching descendant and `QuerySelectorAll(s)` a slice. Both return an error for invalid syntax. A valid query can return nil. |
| Test a relationship | `Matches(s)` tests the element itself. `Closest(s)` checks it and then its ancestors. Both can return a selector error. |
| Follow links | `ParentElement()`, `Children()` and the element sibling methods skip non-elements. `Contains` and `IsConnected` account for template boundaries. |
| Create | `CreateElement(tag)` panics for an invalid name. `CreateTextNode(text)` creates text for insertion. |
| Edit attributes | `GetAttribute` reports presence. `SetAttribute` returns an error for invalid names. `ClassList().Add` rejects empty tokens and tokens containing spaces. `Dataset().Get("userId")` reads `data-user-id`. |
| Move nodes | `Append`, `Prepend`, `Before`, `After` and `ReplaceWith` accept nodes. Pass a text node for a literal string. A rejected `Append` leaves the tree unchanged. |
| Change contents | `SetTextContent` writes text. `SetInnerHTML` and `SetOuterHTML` parse markup. Check the returned error. |
| Serialize | `InnerHTML()` gives the contents, `OuterHTML()` includes the element and `Document.HTML()` renders the document. Each returns a string and an error. |

A slice of results keeps its original membership. The nodes in it
can still change. See [one tree, two APIs](architecture.md#one-tree-two-apis)
and [the badge example](cookbook.md#add-a-badge-after-a-link).
