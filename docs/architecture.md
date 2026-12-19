# godom architecture

godom works on the linked tree produced by `golang.org/x/net/html`.
The caller owns that tree. Parsing creates nodes, queries return pointers
into the tree, and edits update the same nodes and links that the renderer
will read. A program that already has an `*html.Node` can start anywhere in
this process.

## Package boundaries

The root package, `dom`, is sufficient to find, edit and render nodes.
Two optional packages build on it. `css` translates selector syntax into
Go predicates. `webdom` exposes browser-style methods and uses both
packages. The root package imports neither.

![webdom uses css for selectors and dom for operations. css returns a dom.Matcher. All three packages work with html.Node.](assets/packages.svg)

The packages share two contracts. An `*html.Node` identifies a node
in the tree. A [Matcher](../match.go) answers a yes-or-no question about
one node. Keeping the two separate lets callers change how they express
a search without changing the tree or the traversal.

## One tree, two APIs

[webdom.Parse](../webdom/document.go) calls `html.Parse`. Its `Document`,
[Element](../webdom/element.go) and `Text` types give the corresponding
nodes methods. Converting between the APIs preserves identity. For an
element, `webdom.AsElement(n).HTMLNode() == n`. For a text node or nil,
`AsElement` returns nil.

A result slice captures membership at query time. Its pointers still
refer to the original nodes. Moving a node changes its parent even for
code that kept a pointer from an earlier query. Cloning a subtree with
`CloneDeep` creates independent nodes.

## Who decides what matches?

**Traversal chooses the candidates.** [FindNodes](../traverse.go) visits
descendants in document order, excluding the starting node. `Walk`
includes that node and lets the visitor prune a branch. `Closest` starts
at the node and follows parents. All three operate on the existing links.

**A predicate checks each candidate.** A caller can supply a function,
combine helpers with `MatchAll` or use [css.Compile](../css/css.go).
The [selector engine](../css/match.go) checks the rightmost compound
selector first, then follows the required relationships. A query rooted
inside a menu can still use an ancestor outside the search root to decide
whether a link matches.

**Browser-style queries have their own traversal.** [webdom.search](../webdom/webdom.go)
skips the contents of HTML templates. The underlying parser stores them
as children, so `dom.FindNodes` visits them. This is a traversal rule.
For instance, on [main](reference.md#unreleased-on-main) the predicate
`template:has(a)` can match the template itself even when a document
query for `a` skips the anchor inside. The [boundary tests](architecture_test.go)
exercise that distinction.

## Editing the tree

[MoveNode](../manipulate.go) checks the destination, insertion point and
ancestry before detaching a node. This prevents a cycle or a failed move
from disconnecting a subtree. [Convenience operations](../convenience.go)
use these primitives to reorder, wrap and replace nodes. Bulk appends and
prepends can move some nodes while skipping others.

Collect matches before moving or removing them. `Walk` follows the current
links, so detaching the node being visited can disrupt traversal. A slice
from `FindNodes` gives you a stable list to iterate while making edits.

## Text, markup and rendering

`SetText` replaces children with a text node. [SetInnerHTML](../render.go)
parses a fragment in the destination element's context. `RenderNode`
serializes the node and its descendants, while `InnerHTML` returns the
content inside it. The caller remains responsible for [sanitization](reference.md#untrusted-input).

The [navigation lesson](learn.md) illustrates the shared tree. The program
adds a class through `webdom` and replaces the label through `dom`. The
original anchor keeps its identity. The old text node becomes detached.

![The class changes through webdom, the text changes through dom, and rendering escapes the ampersand.](assets/mutation.svg)

[Overview](index.md) · [Reference](reference.md)
