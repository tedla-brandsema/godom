package webdom

import (
	"fmt"
	"strings"

	dom "github.com/tedla-brandsema/godom"
)

// Dataset gives access to the data- attributes of an element. Names are written
// as in JavaScript: userId stands for the attribute data-user-id. Use
// [Element.Dataset] to get one.
type Dataset struct{ e *Element }

// Get returns the value with the given name, and whether there is one.
//
// Unlike in the browser, a missing value is reported by the second result
// instead of by undefined.
func (d Dataset) Get(name string) (string, bool) {
	attr, ok := dataAttr(name)
	if !ok {
		return "", false
	}
	return dom.Attr(d.e.HTMLNode(), attr)
}

// Set sets the value with the given name. It returns an error if the name is
// invalid, such as user-id instead of userId.
//
// Unlike in the browser, an invalid name is an error instead of an exception,
// and names with quotes, < or control characters are invalid too.
func (d Dataset) Set(name, value string) error {
	attr, ok := dataAttr(name)
	if !ok || !dom.SetAttr(d.e.HTMLNode(), attr, value) {
		return fmt.Errorf("webdom: invalid dataset name %q", name)
	}
	return nil
}

// Delete removes the value with the given name, if there is one.
func (d Dataset) Delete(name string) {
	if attr, ok := dataAttr(name); ok {
		dom.RemoveAttr(d.e.HTMLNode(), attr)
	}
}

// All returns a copy of all values by name.
//
// It stands in for looping over dataset in the browser.
func (d Dataset) All() map[string]string {
	all := make(map[string]string)
	for _, a := range d.e.HTMLNode().Attr {
		attr, ok := strings.CutPrefix(a.Key, "data-")
		if !ok || a.Namespace != "" || strings.ContainsFunc(attr, isUpper) {
			continue
		}
		var name strings.Builder
		for i := 0; i < len(attr); i++ {
			if attr[i] == '-' && i+1 < len(attr) && isLower(rune(attr[i+1])) {
				i++
				name.WriteByte(attr[i] + 'A' - 'a')
			} else {
				name.WriteByte(attr[i])
			}
		}
		all[name.String()] = a.Val
	}
	return all
}

// dataAttr returns the attribute for a name. It reports false if there can't be
// one, because a hyphen before a letter is written as a capital instead.
func dataAttr(name string) (string, bool) {
	var b strings.Builder
	b.WriteString("data-")
	var prev rune
	for _, r := range name {
		if prev == '-' && isLower(r) {
			return "", false
		}
		if isUpper(r) {
			b.WriteByte('-')
			b.WriteRune(r + 'a' - 'A')
		} else {
			b.WriteRune(r)
		}
		prev = r
	}
	return b.String(), true
}

func isLower(r rune) bool { return 'a' <= r && r <= 'z' }

func isUpper(r rune) bool { return 'A' <= r && r <= 'Z' }
