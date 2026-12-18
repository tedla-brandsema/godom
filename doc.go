// Package dom provides helpers for finding, changing, creating and rendering
// HTML node trees from [golang.org/x/net/html].
//
// Find nodes with [FindNodes] and a [Matcher], change them with functions such
// as [SetAttr], [SetText] and [MoveNode], and render the result with
// [RenderNode]:
//
//	doc, err := html.Parse(strings.NewReader("<p>Hello</p>"))
//	if err != nil {
//		return err
//	}
//	for _, p := range dom.FindNodes(doc, dom.ByTag("p")) {
//		dom.AddClass(p, "note")
//	}
//	s, err := dom.RenderNode(doc)
//	// s == `<html><head></head><body><p class="note">Hello</p></body></html>`
//
// # Related packages
//
// Package [github.com/tedla-brandsema/godom/css] compiles CSS selectors to
// matchers, for use with functions such as [FindNodes]. Package
// [github.com/tedla-brandsema/godom/webdom] offers the DOM with the types and
// method names known from JavaScript.
//
// # Conventions
//
// All functions accept nil nodes. How they report problems depends on what they
// do:
//   - Functions that can refuse a change, such as moving a node into itself,
//     return a bool.
//   - Functions that parse or render return an error.
//   - Functions that remove something return nothing, as it is gone either way.
//
// Nodes that are already in a tree are moved, so there is no need to detach
// them first.
//
// # Untrusted input
//
// This package works on nodes and does not sanitize. Callers that handle
// untrusted input must sanitize it themselves, for example by running the
// rendered output through an HTML sanitizer.
package dom
