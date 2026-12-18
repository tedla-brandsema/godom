package webdom

import (
	"fmt"
	"slices"
	"strings"

	dom "github.com/tedla-brandsema/godom"
)

// classSpace holds the characters that separate classes.
const classSpace = " \t\n\f\r"

// ClassList gives access to the classes of an element. Use [Element.ClassList]
// to get one.
type ClassList struct{ e *Element }

// Values returns the classes in order, without duplicates.
func (l ClassList) Values() []string {
	val, _ := dom.Attr(l.e.HTMLNode(), "class")
	var classes []string
	for c := range strings.FieldsFuncSeq(val, func(r rune) bool { return strings.ContainsRune(classSpace, r) }) {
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
func (l ClassList) Remove(classes ...string) error {
	if err := checkClasses(classes); err != nil {
		return err
	}
	l.set(slices.DeleteFunc(l.Values(), func(c string) bool {
		return slices.Contains(classes, c)
	}))
	return nil
}

// Toggle removes the class if the element has it and adds it otherwise, and
// reports whether the element has it now. It returns an error if the class is
// empty or contains whitespace.
func (l ClassList) Toggle(class string) (bool, error) {
	if l.Contains(class) {
		return false, l.Remove(class)
	}
	if err := l.Add(class); err != nil {
		return false, err
	}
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
		if c == "" || strings.ContainsAny(c, classSpace) {
			return fmt.Errorf("webdom: invalid class name %q", c)
		}
	}
	return nil
}
