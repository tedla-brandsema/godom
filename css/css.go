// Package css compiles CSS selectors to matchers for package dom.
//
//	links := dom.FindNodes(doc, css.MustCompile("nav > a.external[href]"))
//
// # Supported selectors
//
//   - Elements: tag and *
//   - IDs and classes: #id and .class
//   - Attributes: [a], [a=v], [a~=v], [a|=v], [a^=v], [a$=v] and [a*=v],
//     optionally with an i or s flag, as in [a=v i]
//   - Combinators: A B, A > B, A + B and A ~ B
//   - Lists: A, B
//   - Logic: :is(), :where(), :not() and :has()
//   - Position: :root, :scope, :empty, :first-child, :last-child, :only-child,
//     :nth-child(), :nth-last-child(), :first-of-type, :last-of-type,
//     :only-of-type, :nth-of-type() and :nth-last-of-type()
//   - Forms: :checked, :disabled, :enabled, :required and :optional
//
// Anything else, such as :hover, is an error rather than a selector that never
// matches. So is a missing closing bracket, parenthesis or quote at the end of a
// selector, which browsers add silently. An invalid selector inside :is() or
// :where() is an error too, where browsers skip it.
//
// :checked goes by the HTML, as there is no user to change a form: it matches
// checkboxes and radio buttons with a checked attribute, and the options that are
// selected when a page loads. Unlike in the browser, it matches every radio
// button with that attribute, also if several are in the same group.
//
// The contents of a template are its children here, unlike in the browser. So
// :empty doesn't match a template with contents, and :has() looks inside it.
//
// As in the browser, ancestors and siblings outside the root of a search count:
// searching inside a nav for "nav a" finds its links.
package css

import (
	"fmt"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// Compile parses a selector and returns a matcher for it. The matcher can be
// reused, also by multiple goroutines at once.
//
// :scope matches the root element of the document. Use [CompileScoped] to let it
// match another element.
func Compile(selector string) (dom.Matcher, error) {
	return CompileScoped(selector, nil)
}

// CompileScoped is like [Compile], but :scope matches the given element. That
// makes it possible to find the children of an element, for example:
//
//	match, err := css.CompileScoped(":scope > li", ul)
//	...
//	items := dom.FindNodes(ul, match)
//
// If scope is nil or not an element, :scope matches the root element of the
// document.
func CompileScoped(selector string, scope *html.Node) (dom.Matcher, error) {
	p := parser{s: selector, scope: scope}
	list, err := p.parseList(false, false)
	if err != nil {
		return nil, fmt.Errorf("css: invalid selector %q: %w", selector, err)
	}
	return list.match, nil
}

// MustCompile is like [Compile], but panics if the selector can't be parsed. It
// is meant for selectors that are fixed in the program.
func MustCompile(selector string) dom.Matcher {
	match, err := Compile(selector)
	if err != nil {
		panic(err)
	}
	return match
}
