package dom

import (
	"strings"

	"golang.org/x/net/html"
)

// Matcher reports whether a node is one to look for.
type Matcher func(n *html.Node) bool

// ByTag matches elements with the given tag name, ignoring case.
func ByTag(tag string) Matcher {
	return func(n *html.Node) bool {
		return isElement(n) && strings.EqualFold(n.Data, tag)
	}
}

// ByID matches elements with the given id.
func ByID(id string) Matcher {
	return ByAttrVal("id", id)
}

// ByClass matches elements that have the given class, possibly among others.
func ByClass(class string) Matcher {
	return func(n *html.Node) bool {
		return isElement(n) && HasClass(n, class)
	}
}

// ByAttr matches elements that have the named attribute, whatever its value.
func ByAttr(name string) Matcher {
	return func(n *html.Node) bool {
		_, ok := Attr(n, name)
		return ok && isElement(n)
	}
}

// ByAttrVal matches elements whose named attribute is exactly val. An empty val
// matches attributes that are present but empty, not missing ones.
func ByAttrVal(name, val string) Matcher {
	return func(n *html.Node) bool {
		got, ok := Attr(n, name)
		return ok && got == val && isElement(n)
	}
}

// MatchAll matches nodes that all of the given matchers match. Without any, it
// matches every node.
//
// Matchers are tried in order until one fails, so put cheap ones such as [ByTag]
// before expensive ones such as [Inside].
func MatchAll(matchers ...Matcher) Matcher {
	return func(n *html.Node) bool {
		for _, match := range matchers {
			if !match(n) {
				return false
			}
		}
		return true
	}
}

// Inside matches nodes that have an ancestor that matches. All ancestors count,
// including the root of a search and those above it.
func Inside(match Matcher) Matcher {
	return func(n *html.Node) bool {
		return n != nil && Closest(n.Parent, match) != nil
	}
}
