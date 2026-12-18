package webdom

import (
	"fmt"
	"slices"
	"strings"

	dom "github.com/tedla-brandsema/godom"
)

// space holds the characters that HTML counts as whitespace.
const space = " \t\n\f\r"

func isSpace(r rune) bool { return strings.ContainsRune(space, r) }

// ClassList gives access to the classes of an element. Use [Element.ClassList]
// to get one.
type ClassList struct{ e *Element }

// Values returns the classes in order, without duplicates.
//
// It stands in for looping over classList in the browser.
func (l ClassList) Values() []string {
	val, _ := dom.Attr(l.e.HTMLNode(), "class")
	var classes []string
	for c := range strings.FieldsFuncSeq(val, isSpace) {
		if !slices.Contains(classes, c) {
			classes = append(classes, c)
		}
	}
	return classes
}

// Contains reports whether the element has the given class.
func (l ClassList) Contains(class string) bool {
	return dom.HasClass(l.e.HTMLNode(), class)
}

// Add adds the classes the element doesn't have yet. It returns an error, and
// adds none of them, if one is empty or contains whitespace.
//
// Unlike in the browser, an invalid class is an error instead of an exception.
func (l ClassList) Add(classes ...string) error {
	if err := checkClasses(classes); err != nil {
		return err
	}
	all := l.Values()
	for _, c := range classes {
		if !slices.Contains(all, c) {
			all = append(all, c)
		}
	}
	l.set(all)
	return nil
}

// Remove removes the given classes. It returns an error, and removes none of
// them, if one is empty or contains whitespace.
//
// Unlike in the browser, an invalid class is an error instead of an exception.
func (l ClassList) Remove(classes ...string) error {
	if err := checkClasses(classes); err != nil {
		return err
	}
	l.set(slices.DeleteFunc(l.Values(), func(c string) bool {
		return slices.Contains(classes, c)
	}))
	return nil
}

// Toggle removes the class if the element has it and adds it otherwise. With
// force, it only adds it if that is true, and only removes it if that is false. It
// reports whether the element has the class now, and returns an error if the class
// is empty or contains whitespace.
//
// Unlike in the browser, an invalid class is an error instead of an exception.
func (l ClassList) Toggle(class string, force ...bool) (bool, error) {
	has := l.Contains(class)
	if err := checkClasses([]string{class}); err != nil {
		return has, err
	}
	want := !has
	if len(force) > 0 {
		want = force[0]
	}
	switch {
	case want && !has:
		return true, l.Add(class)
	case !want && has:
		return false, l.Remove(class)
	}
	return want, nil
}

// Replace puts class in the place of old, and reports whether the element had
// that. It returns an error if either is empty or contains whitespace.
//
// Unlike in the browser, an invalid class is an error instead of an exception.
func (l ClassList) Replace(old, class string) (bool, error) {
	if err := checkClasses([]string{old, class}); err != nil {
		return false, err
	}
	if !l.Contains(old) {
		return false, nil
	}
	var classes []string
	for _, c := range l.Values() {
		if c == old {
			c = class
		}
		if !slices.Contains(classes, c) {
			classes = append(classes, c)
		}
	}
	l.set(classes)
	return true, nil
}

// set writes the class attribute. As in the browser, it is left empty rather
// than removed if there are no classes, but not added for that.
func (l ClassList) set(classes []string) {
	if len(classes) == 0 && !l.e.HasAttribute("class") {
		return
	}
	dom.SetAttr(l.e.HTMLNode(), "class", strings.Join(classes, " "))
}

func checkClasses(classes []string) error {
	for _, c := range classes {
		if c == "" || strings.ContainsAny(c, space) {
			return fmt.Errorf("webdom: invalid class name %q", c)
		}
	}
	return nil
}
