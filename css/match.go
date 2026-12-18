package css

import (
	"slices"
	"strconv"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

// list is a comma-separated list of selectors, of which one has to match.
type list []complexSelector

func (l list) match(n *html.Node) bool {
	if n == nil || n.Type != html.ElementNode {
		return false
	}
	for _, c := range l {
		if c.match(n, len(c)-1) == matches {
			return true
		}
	}
	return false
}

// complexSelector is a sequence of compound selectors, such as "nav > a.b".
type complexSelector []compound

// compound is a sequence of simple selectors that apply to the same element,
// such as "a.b".
type compound struct {
	combinator byte // how it relates to the previous compound: ' ', '>', '+' or '~'
	matchers   []dom.Matcher
}

func (c compound) match(n *html.Node) bool {
	for _, match := range c.matchers {
		if !match(n) {
			return false
		}
	}
	return true
}

// result says whether an element matches and, if not, where looking further is
// pointless. Without that, a selector such as "a b c d" would try every
// combination of ancestors.
type result int

const (
	matches      result = iota
	fails               // this element doesn't match, but others might
	failsSibling        // nor do its preceding siblings
	failsAll            // nor do its preceding siblings and ancestors
)

// match reports whether n matches c up to and including compound i. It works
// from right to left, as n is what the last compound has to match.
func (c complexSelector) match(n *html.Node, i int) result {
	if !c[i].match(n) {
		return fails
	}
	if i == 0 {
		return matches
	}
	switch c[i].combinator {
	case '>':
		p := parentElement(n)
		if p == nil {
			return failsAll
		}
		return c.match(p, i-1)
	case '+':
		p := dom.PrevElement(n)
		if p == nil {
			return failsSibling
		}
		return c.match(p, i-1)
	case '~':
		for p := dom.PrevElement(n); p != nil; p = dom.PrevElement(p) {
			if r := c.match(p, i-1); r != fails {
				return r
			}
		}
		return failsSibling
	default:
		for p := parentElement(n); p != nil; p = parentElement(p) {
			if r := c.match(p, i-1); r == matches || r == failsAll {
				return r
			}
		}
		return failsAll
	}
}

func parentElement(n *html.Node) *html.Node {
	if n.Parent == nil || n.Parent.Type != html.ElementNode {
		return nil
	}
	return n.Parent
}

func isFirstChild(n *html.Node) bool { return dom.PrevElement(n) == nil }

func isLastChild(n *html.Node) bool { return dom.NextElement(n) == nil }

// nthChild matches elements whose position among their siblings, counting from
// 1, is a*k+b for some k >= 0.
func nthChild(a, b int) dom.Matcher {
	return func(n *html.Node) bool {
		pos := 1
		for p := dom.PrevElement(n); p != nil; p = dom.PrevElement(p) {
			pos++
		}
		if a == 0 {
			return pos == b
		}
		return (pos-b)%a == 0 && (pos-b)/a >= 0
	}
}

func not(l list) dom.Matcher {
	return func(n *html.Node) bool { return !l.match(n) }
}

// isScope matches scope or, if that is not an element, the root element.
func isScope(scope *html.Node) dom.Matcher {
	if scope != nil && scope.Type == html.ElementNode {
		return func(n *html.Node) bool { return n == scope }
	}
	return func(n *html.Node) bool { return n.Parent != nil && n.Parent.Type == html.DocumentNode }
}

// isEmpty reports whether n has no elements and no text, not even whitespace.
func isEmpty(n *html.Node) bool {
	for c := range n.ChildNodes() {
		if c.Type == html.ElementNode || c.Type == html.TextNode && c.Data != "" {
			return false
		}
	}
	return true
}

func isChecked(n *html.Node) bool {
	switch {
	case isHTML(n, "input"):
		typ, _ := dom.Attr(n, "type")
		typ = lower(typ)
		return (typ == "checkbox" || typ == "radio") && hasAttr(n, "checked")
	case isHTML(n, "option"):
		return isSelected(n)
	}
	return false
}

// isSelected reports whether an option is selected when a page loads. If a
// select allows only one, that is the last option with a selected attribute. A
// dropdown without any selects its first option that isn't disabled.
func isSelected(option *html.Node) bool {
	selected := hasAttr(option, "selected")
	sel := option.Parent
	if isHTML(sel, "optgroup") {
		sel = sel.Parent
	}
	if !isHTML(sel, "select") || hasAttr(sel, "multiple") {
		return selected
	}
	if !selected {
		size, _ := dom.Attr(sel, "size")
		if rows, err := strconv.Atoi(size); err == nil && rows > 1 {
			return false // a list instead of a dropdown
		}
	}

	var last, first *html.Node // with a selected attribute, and not disabled
	visit := func(n *html.Node, disabled bool) {
		if !isHTML(n, "option") {
			return
		}
		if hasAttr(n, "selected") {
			last = n
		}
		if first == nil && !disabled && !hasAttr(n, "disabled") {
			first = n
		}
	}
	for c := range sel.ChildNodes() {
		visit(c, false)
		if isHTML(c, "optgroup") {
			disabled := hasAttr(c, "disabled")
			for o := range c.ChildNodes() {
				visit(o, disabled)
			}
		}
		if !selected && (last != nil || first != nil && first != option) {
			return false // no need to look at the other options
		}
	}
	if last != nil {
		return option == last
	}
	return option == first
}

// isHTML reports whether n is an HTML element with the given tag, rather than
// one from SVG or MathML.
func isHTML(n *html.Node, tag string) bool {
	return n != nil && n.Type == html.ElementNode && n.Namespace == "" && n.Data == tag
}

func hasAttr(n *html.Node, name string) bool {
	_, ok := dom.Attr(n, name)
	return ok
}

// attribute matches elements whose named attribute relates to val as op says.
// An op of 0 only requires the attribute to be present. The flag is 'i' or 's'
// to ignore or respect case, or 0 for the default.
func attribute(name string, op byte, val string, flag byte) dom.Matcher {
	lowerName, lowerVal := lower(name), lower(val)
	foldHTML := flag == 'i' || flag == 0 && slices.Contains(foldedAttrs, lowerName)

	return func(n *html.Node) bool {
		// Only HTML ignores the case of attribute names, not SVG and MathML.
		key, fold := lowerName, foldHTML
		if n.Namespace != "" {
			key, fold = name, flag == 'i'
		}
		got, ok := dom.Attr(n, key)
		if !ok {
			return false
		}
		want := val
		if fold {
			got, want = lower(got), lowerVal
		}
		return compare(got, op, want)
	}
}

func compare(got string, op byte, want string) bool {
	switch op {
	case 0:
		return true
	case '=':
		return got == want
	case '|':
		rest, ok := strings.CutPrefix(got, want)
		return ok && (rest == "" || rest[0] == '-')
	case '~':
		for word := range strings.FieldsFuncSeq(got, isSpaceRune) {
			if word == want {
				return true
			}
		}
		return false
	}
	if want == "" {
		return false // per the spec, rather than matching everything
	}
	switch op {
	case '^':
		return strings.HasPrefix(got, want)
	case '$':
		return strings.HasSuffix(got, want)
	default: // '*'
		return strings.Contains(got, want)
	}
}

// foldedAttrs are the attributes whose values HTML compares without regard to
// case, see https://html.spec.whatwg.org/#case-sensitivity-of-selectors.
var foldedAttrs = []string{
	"accept", "accept-charset", "align", "alink", "axis", "bgcolor", "charset",
	"checked", "clear", "codetype", "color", "compact", "declare", "defer",
	"dir", "direction", "disabled", "enctype", "face", "frame", "hreflang",
	"http-equiv", "lang", "language", "link", "media", "method", "multiple",
	"nohref", "noresize", "noshade", "nowrap", "readonly", "rel", "rev",
	"rules", "scope", "scrolling", "selected", "shape", "target", "text",
	"type", "valign", "valuetype", "vlink",
}

// lower lowercases ASCII letters only, as CSS does.
func lower(s string) string {
	return strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}
