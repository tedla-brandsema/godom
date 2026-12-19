# godom architecture

A search in godom returns pointers into the HTML tree you already own.
Edits through any of the three packages affect that same tree.

## Introduction

Suppose one part of a program finds links and another rewrites a menu.
If each worked on a separate copy of the page, the program would have
to reconcile the edits before it could render the result. Sharing the
nodes makes the changes immediately available to both parts.

There is a consequence for callers that keep search results. The list
of matches records what the search found at that moment. The nodes in
the list can still change. Knowing which of those two things you need
helps you decide when to search again or make a copy.

## From input to output

In the [Quickstart](learn.md), a menu and a footer contain identical
links to `/docs`. Only the menu link should identify the current page.

1. `html.Parse` reads the markup and constructs a document. Each link
   has its own node. Following their parent pointers leads to different
   parts of the tree.
2. [FindNodes](../traverse.go) visits descendants in document order.
   The [matcher](../match.go) checks the tag and destination, then
   follows the parents to find a `nav` ancestor. Both links pass
   the first two checks. Only the menu link passes the third.
3. The caller checks that the result has exactly one entry.
   [SetAttr](../attr.go) updates that node's attributes. Nothing has
   been written to a file.
4. [InnerHTML](../render.go) renders the contents of the body from the
   current tree. That string contains the new attribute. The original
   input string still contains the original markup.

Parsing, searching and rendering are separate operations. If your
application already has an `*html.Node`, you can start at step 2.
If all you need is a list of destinations, read the matching attributes
and skip the edit and rendering steps.

## Package boundaries

The root package, `dom`, provides the searches, edits and rendering
above. Two optional packages build on it. `css` compiles a selector
into a Go matching function. `webdom` provides methods familiar from
JavaScript and uses both packages internally.

![webdom uses css for selectors and dom for operations. css produces a matcher that dom can use on existing HTML nodes.](assets/packages.svg)

A `dom.Matcher` answers a yes-or-no question about one node. The
function that walks the tree decides which nodes to ask about. You can
therefore replace a hand-written condition with a CSS selector without
changing your traversal or making a second tree.

## One tree, two APIs

[webdom.Parse](../webdom/document.go) calls `html.Parse`. Its `Document`,
[Element](../webdom/element.go) and `Text` types give the corresponding
nodes methods. For an element, `webdom.AsElement(n).HTMLNode() == n`.
For a text node or nil, `AsElement` returns nil.

Imagine a navigation menu containing one Docs link and an empty sidebar.
A search with `links := dom.FindNodes(nav, dom.ByTag("a"))` returns
the link. You keep that result in `links`, then move the anchor to
the sidebar with `dom.MoveNode`.

![The saved link now has aside as its parent. The same pointer still reaches it even though a new search under nav finds nothing.](assets/move.svg)

`links[0]` still refers to the same anchor. Its parent is now `aside`.
Search the menu again to learn what it contains now. If you also need
the original subtree, call `CloneDeep` **before** editing. The
[identity test](architecture_test.go) checks both outcomes.

## Who decides what matches?

[FindNodes](../traverse.go) excludes the starting node. `Walk` includes
it and lets you skip a branch. `Closest` starts with the node and
follows its parents. Choose a traversal based on which nodes can be
answers to your question.

A matcher can inspect nodes outside that set. For example, when you
search inside a menu for `nav a`, the menu itself is outside the list
of candidates. The [selector matcher](../css/match.go) can still use
it as an ancestor to establish that the anchor qualifies.

### Template contents

The parser stores template contents as child nodes. A `dom.FindNodes`
search for links sees both Draft and Live in this fragment.

```html
<template><a>Draft</a></template><a>Live</a>
```

A [webdom document query](../webdom/webdom.go) for `a` skips template
contents and finds only Live. On the [development version](reference.md#unreleased-on-main),
`template:has(a)` can still match the template itself. The query visits
the template, then its matcher looks inside it. The [boundary tests](architecture_test.go)
cover this distinction.

## Editing the tree

[MoveNode](../manipulate.go) checks the destination, insertion point and
ancestry before detaching a node. Trying to move a list inside one of
its own items would create a cycle. The operation returns `false` and
leaves the list in place. [Bulk appends and prepends](../convenience.go)
can succeed for some nodes while skipping others.

Collect matches before moving or removing them. `Walk` follows the current
links, so detaching the node being visited can disrupt traversal. A slice
from `FindNodes` gives you a stable list to iterate while making edits.

## Text, markup and rendering

The [direct link recipe](cookbook.md#choose-a-direct-link) adds a class
through `webdom` and changes the label through `dom`. The anchor keeps
its identity. `SetText` detaches the old text node and creates a new
one containing a literal ampersand.

![Both edits reach the same link. Its label contains a literal ampersand that becomes an HTML entity when rendered.](assets/mutation.svg)

Use [SetInnerHTML](../render.go) to parse a fragment in the destination
element's context. Use `SetText` for a literal label. `RenderNode`
includes the element itself and `InnerHTML` returns the contents.
Neither operation [sanitizes input](reference.md#untrusted-input).
