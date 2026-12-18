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
//   - Pseudo-classes: :not(), :first-child, :last-child and :nth-child()
//
// Anything else, such as :hover, is an error rather than a selector that never
// matches. So is a missing closing bracket, parenthesis or quote at the end of a
// selector, which browsers add silently.
//
// As in the browser, ancestors and siblings outside the root of a search count:
// searching inside a nav for "nav a" finds its links.
package css

import (
	"fmt"

	dom "github.com/tedla-brandsema/godom"
)

// Compile parses a selector and returns a matcher for it. The matcher can be
// reused, also by multiple goroutines at once.
func Compile(selector string) (dom.Matcher, error) {
	p := parser{s: selector}
	list, err := p.parseList(false)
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
