//go:build firefox

package webdom

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tedla-brandsema/godom/internal/firefox"
	"golang.org/x/net/html"
)

var seed = flag.Uint64("seed", 1, "seed for the random pages and calls")

//go:embed testdata/firefox.js
var script string

// call is a method call. The target is the position of an element.
type call struct {
	Name   string `json:"name"`
	Target int    `json:"target"`
	Args   []any  `json:"args"`
}

type sequence struct {
	Page  string `json:"page"`
	Calls []call `json:"calls"`
}

// step is the outcome of a call: what it returned and the tree after it.
type step struct {
	Result, Tree string
	Threw        bool
}

// Test_firefox compares random sequences of method calls with Firefox. Run it with
// go test -tags firefox ./webdom, and add -args -seed 2 for other random data.
func Test_firefox(t *testing.T) {
	r := rand.New(rand.NewPCG(*seed, 0))
	names := slices.Sorted(maps.Keys(calls))
	used := make(map[string]int)
	var sequences []sequence
	var got [][]step
	for range 3000 {
		w := newWorld(t, r)
		for range 30 {
			w.call(t, names[r.IntN(len(names))])
			if n := len(w.steps); n > 0 && w.steps[n-1].Threw {
				break // the browser can have changed the tree halfway
			}
		}
		for _, c := range w.Calls {
			used[c.Name]++
		}
		sequences = append(sequences, w.sequence)
		got = append(got, w.steps)
	}
	for _, name := range names {
		if used[name] == 0 {
			t.Errorf("%s was never called", name)
		}
	}

	var want [][]step
	if err := firefox.Run(script, sequences, &want); err != nil {
		t.Fatal(err)
	}
	steps, threw, different := 0, 0, 0
	for i, s := range sequences {
		for j, c := range s.Calls {
			steps++
			if j < len(want[i]) && got[i][j] == want[i][j] {
				if got[i][j].Threw {
					threw++
				}
				continue
			}
			if different++; different <= 5 {
				var w any = "nothing"
				if j < len(want[i]) {
					w = want[i][j]
				}
				t.Errorf("%+v, call %d on %s:\ngot     %+v\nfirefox %+v", c, j, s.Page, got[i][j], w)
			}
			break // the trees differ from here on
		}
	}
	t.Logf("seed %d: compared %d calls in %d sequences, %d with an error, %d different",
		*seed, steps, len(sequences), threw, different)
}

// world is a document with the nodes that calls can use.
type world struct {
	sequence
	*rand.Rand
	doc   *Document
	els   []*Element
	texts []*Text
	steps []step
	args  []any // of the current call
}

func newWorld(t *testing.T, r *rand.Rand) *world {
	w := &world{Rand: r}
	w.Page = "<!DOCTYPE html><body>" + w.element(3) + w.element(3) + w.element(2)
	w.doc = parse(t, w.Page)
	w.els, _ = w.doc.QuerySelectorAll("*")
	var collect func(n *html.Node)
	collect = func(n *html.Node) {
		if isTemplate(n) {
			return
		}
		for c := range n.ChildNodes() {
			if text := AsText(c); text != nil {
				w.texts = append(w.texts, text)
			}
			collect(c)
		}
	}
	collect(w.doc.HTMLNode())
	return w
}

// errSkip is returned by calls that don't apply, or are a known difference.
var errSkip = errors.New("skip")

func (w *world) call(t *testing.T, name string) {
	target := w.IntN(len(w.els))
	w.args = []any{}
	before := show(w.doc.HTMLNode())
	result, err := calls[name](w, w.els[target])
	if err == errSkip {
		return
	}
	after := show(w.doc.HTMLNode())
	w.Calls = append(w.Calls, call{name, target, w.args})
	if err != nil {
		if after != before {
			t.Errorf("%s returned %v, but changed the tree", name, err)
		}
		w.steps = append(w.steps, step{Threw: true})
		return
	}
	w.steps = append(w.steps, step{Result: result, Tree: after})
}

func (w *world) element(depth int) string {
	if w.IntN(12) == 0 {
		return "<br>"
	}
	if w.IntN(12) == 0 {
		return "<template>q<i>z</i></template>"
	}
	tag := w.pick("div", "span", "section")
	s := "<" + tag + w.pick("", "", ` id="x"`, ` data-user-id="5" data-a=b`) +
		w.pick("", ` class="a b"`, ` class=" b  a b"`, ` class=""`) + ">"
	if depth > 0 {
		for range w.IntN(4) {
			s += w.pick("", " ", "t", "<!--c-->") + w.element(depth-1)
		}
	}
	return s + "</" + tag + ">"
}

func (w *world) pick(s ...string) string { return s[w.IntN(len(s))] }

// arg picks a string and adds it to the arguments.
func (w *world) arg(s ...string) string {
	v := w.pick(s...)
	w.args = append(w.args, v)
	return v
}

// selector adds a selector to the arguments.
func (w *world) selector() string {
	return w.arg("div", "*", "div span", ".a", "#x", "i", "div > *", "span + span", ":first-child", "template *", "a[",
		":scope", ":scope > *", ":not(:scope)", "* > :scope", ":is(.a, #x) > *", "div:empty",
		"div:has(> span)", ":has(+ span)", ":root", "* > :only-of-type")
}

// force adds an optional boolean to the arguments.
func (w *world) force() []bool {
	if w.IntN(3) == 0 {
		return nil
	}
	v := w.IntN(2) == 0
	w.args = append(w.args, v)
	return []bool{v}
}

// node picks an existing node and adds it to the arguments. The root, head and
// body are picked less often, as most calls fail with them.
func (w *world) node() Node {
	if len(w.texts) > 0 && w.IntN(4) == 0 {
		i := w.IntN(len(w.texts))
		w.args = append(w.args, "t"+strconv.Itoa(i))
		return w.texts[i]
	}
	i := w.IntN(len(w.els))
	if i < 3 && w.IntN(4) > 0 {
		i = len(w.els) - 1
	}
	w.args = append(w.args, i)
	return w.els[i]
}

// nodes picks up to three nodes, of which some are new.
func (w *world) nodes() []Node {
	var nodes []Node
	for range w.IntN(4) {
		switch w.IntN(5) {
		case 0:
			text := w.doc.CreateTextNode("n")
			w.texts = append(w.texts, text)
			w.args = append(w.args, "new text")
			nodes = append(nodes, text)
		case 1:
			e := w.doc.CreateElement("B")
			w.els = append(w.els, e)
			w.args = append(w.args, "new element")
			nodes = append(nodes, e)
		default:
			nodes = append(nodes, w.node())
		}
	}
	return nodes
}

// child adds a child of e to the arguments, or mostly something else if it has
// none.
func (w *world) child(e *Element) Node {
	if children := e.Children(); len(children) > 0 && w.IntN(5) > 0 {
		if i := slices.Index(w.els, children[w.IntN(len(children))]); i >= 0 {
			w.args = append(w.args, i)
			return w.els[i]
		}
	}
	return w.node()
}

func (w *world) names(elems ...*Element) string {
	var s []string
	for _, e := range elems {
		if i := slices.Index(w.els, e); e == nil {
			s = append(s, "nil")
		} else if i < 0 {
			s = append(s, "?")
		} else {
			s = append(s, strconv.Itoa(i))
		}
	}
	return strings.Join(s, " ")
}

type callFunc func(w *world, e *Element) (string, error)

// onParent is for calls that depend on the children of e. It skips void elements
// and templates, where children are a documented difference.
func onParent(f callFunc) callFunc {
	return func(w *world, e *Element) (string, error) {
		if n := e.HTMLNode(); n.Data == "br" || isTemplate(n) {
			return "", errSkip
		}
		return f(w, e)
	}
}

func withNodes(f func(*Element, ...Node) error) callFunc {
	return func(w *world, e *Element) (string, error) {
		nodes := w.nodes()
		// Placing the root next to itself is a documented difference.
		if len(nodes) == 1 && nodes[0] == Node(e) && e == w.doc.DocumentElement() {
			return "", errSkip
		}
		return "", f(e, nodes...)
	}
}

// onText is for calls on a random text node, which is the first argument.
func onText(f func(w *world, t *Text) (string, error)) callFunc {
	return func(w *world, _ *Element) (string, error) {
		if len(w.texts) == 0 {
			return "", errSkip
		}
		i := w.IntN(len(w.texts))
		w.args = append(w.args, i)
		return f(w, w.texts[i])
	}
}

func textWithNodes(f func(*Text, ...Node) error) callFunc {
	return onText(func(w *world, t *Text) (string, error) { return "", f(t, w.nodes()...) })
}

// calls has the same keys as in testdata/firefox.js.
var calls = map[string]callFunc{
	"append":          onParent(withNodes((*Element).Append)),
	"prepend":         onParent(withNodes((*Element).Prepend)),
	"before":          withNodes((*Element).Before),
	"after":           withNodes((*Element).After),
	"replaceWith":     withNodes((*Element).ReplaceWith),
	"replaceChildren": onParent(withNodes((*Element).ReplaceChildren)),
	"appendChild":     onParent(func(w *world, e *Element) (string, error) { return "", e.AppendChild(w.node()) }),
	"insertBefore": onParent(func(w *world, e *Element) (string, error) {
		n := w.node()
		if w.IntN(5) == 0 {
			w.args = append(w.args, nil)
			return "", e.InsertBefore(n, nil)
		}
		return "", e.InsertBefore(n, w.child(e))
	}),
	"replaceChild": onParent(func(w *world, e *Element) (string, error) {
		n := w.node()
		return "", e.ReplaceChild(n, w.child(e))
	}),
	"removeChild": onParent(func(w *world, e *Element) (string, error) { return "", e.RemoveChild(w.child(e)) }),
	"remove": func(w *world, e *Element) (string, error) {
		if slices.Index(w.els, e) < 3 {
			return "", errSkip // without root, head or body there is little left to test
		}
		e.Remove()
		return "", nil
	},
	"insertAdjacentHTML": onParent(func(w *world, e *Element) (string, error) {
		position := w.arg("beforebegin", "afterbegin", "BeforeEnd", "afterend", "beforebegin", "afterbegin", "BeforeEnd", "afterend", "x")
		return "", e.InsertAdjacentHTML(position, w.arg("", "a<b>c</b>", "<tr><td>x", "<p>1<p>2", "<template>k</template>&lt;"))
	}),
	"insertAdjacentElement": onParent(func(w *world, e *Element) (string, error) {
		position, i := w.arg("beforebegin", "afterbegin", "beforeend", "afterend"), w.IntN(len(w.els))
		if w.els[i] == e && e == w.doc.DocumentElement() {
			return "", errSkip // a documented difference
		}
		w.args = append(w.args, i)
		return "", e.InsertAdjacentElement(position, w.els[i])
	}),
	"insertAdjacentText": onParent(func(w *world, e *Element) (string, error) {
		return "", e.InsertAdjacentText(w.arg("beforebegin", "afterbegin", "beforeend", "afterend"), "n")
	}),
	"setTextContent": onParent(func(w *world, e *Element) (string, error) { return "", e.SetTextContent(w.arg("", "x<y")) }),
	"setInnerHTML": onParent(func(w *world, e *Element) (string, error) {
		return "", e.SetInnerHTML(w.arg("", "a<b>c</b>", "<i class=a></i>t<br>", "x<p>1<p>2", "<template>k</template>&lt;", "<title>t</title><body class=q>u"))
	}),
	"setOuterHTML": func(w *world, e *Element) (string, error) {
		if e == w.doc.Head() || e == w.doc.Body() {
			return "", errSkip // without them there is little left to test
		}
		return "", e.SetOuterHTML(w.arg("", "a<b>c</b>", "<p>1<p>2", "<tr><td>x"))
	},
	"cloneNode": onParent(func(w *world, e *Element) (string, error) {
		deep := w.IntN(2) == 0
		w.args = append(w.args, deep)
		w.els = append(w.els, e.CloneNode(deep))
		return "", nil
	}),

	"textContent": func(_ *world, e *Element) (string, error) { return e.TextContent(), nil },
	"navigate": onParent(func(w *world, e *Element) (string, error) {
		around := []*Element{e.ParentElement(), e.FirstElementChild(), e.LastElementChild(), e.NextElementSibling(), e.PreviousElementSibling()}
		return w.names(append(around, e.Children()...)...) + " " + e.TagName() + " " + e.ID(), nil
	}),
	"contains": func(w *world, e *Element) (string, error) {
		n := w.node()
		return fmt.Sprint(e.Contains(n), w.doc.Contains(n), e.Contains(nil)), nil
	},
	"isConnected": func(_ *world, e *Element) (string, error) { return fmt.Sprint(e.IsConnected()), nil },
	"isEqualNode": onParent(func(w *world, e *Element) (string, error) {
		return fmt.Sprint(e.IsEqualNode(w.node()), e.IsEqualNode(e.CloneNode(true)), e.IsEqualNode(e.CloneNode(false)), e.IsEqualNode(nil)), nil
	}),

	"getAttribute": func(w *world, e *Element) (string, error) {
		return optional(e.GetAttribute(w.arg("title", "ID", "class")))
	},
	"setAttribute": func(w *world, e *Element) (string, error) {
		return "", e.SetAttribute(w.arg("title", "ID", "Data-Q", "class", "title", "ID", "Data-Q", "class", "a b", ""), "v w")
	},
	"removeAttribute": func(w *world, e *Element) (string, error) {
		e.RemoveAttribute(w.arg("title", "ID", "class"))
		return "", nil
	},
	"toggleAttribute": func(w *world, e *Element) (string, error) {
		name := w.arg("title", "class", "ID", "title", "class", "ID", "a b")
		has, err := e.ToggleAttribute(name, w.force()...)
		return fmt.Sprint(has), err
	},
	"getAttributeNames": func(_ *world, e *Element) (string, error) { return strings.Join(e.GetAttributeNames(), ","), nil },
	"setID": func(_ *world, e *Element) (string, error) {
		e.SetID("x")
		return "", nil
	},
	"setClassName": func(w *world, e *Element) (string, error) {
		e.SetClassName(w.arg("", "c  a", "b"))
		return e.ClassName(), nil
	},

	"classAdd": func(w *world, e *Element) (string, error) { return "", e.ClassList().Add(w.classes()...) },
	"classRemove": func(w *world, e *Element) (string, error) {
		return "", e.ClassList().Remove(w.classes()...)
	},
	"classToggle": func(w *world, e *Element) (string, error) {
		class := w.classes()[0]
		w.args = w.args[:1]
		has, err := e.ClassList().Toggle(class, w.force()...)
		return fmt.Sprint(has), err
	},
	"classReplace": func(w *world, e *Element) (string, error) {
		old := w.arg("a", "b", "c", "d")
		ok, err := e.ClassList().Replace(old, w.arg("a", "b", "c", "d", "a", "b", "c", "d", "", "a b"))
		return fmt.Sprint(ok), err
	},
	"classValues": func(_ *world, e *Element) (string, error) {
		return strings.Join(e.ClassList().Values(), ",") + " " + fmt.Sprint(e.ClassList().Contains("a")), nil
	},

	"dataGet": func(w *world, e *Element) (string, error) {
		return optional(e.Dataset().Get(w.arg("userId", "user-id", "a", "UserId", "x")))
	},
	"dataSet": func(w *world, e *Element) (string, error) {
		return "", e.Dataset().Set(w.arg("userId", "a", "UserId", "b-C", "b-1", "-", "user-id", "x y"), "v")
	},
	"dataDelete": func(w *world, e *Element) (string, error) {
		e.Dataset().Delete(w.arg("userId", "user-id", "a", "UserId"))
		return "", nil
	},
	"dataAll": func(_ *world, e *Element) (string, error) {
		all := e.Dataset().All()
		var s []string
		for _, name := range slices.Sorted(maps.Keys(all)) {
			s = append(s, name+"="+all[name])
		}
		return strings.Join(s, ","), nil
	},

	"querySelector": func(w *world, e *Element) (string, error) {
		found, err := e.QuerySelector(w.selector())
		return w.names(found), err
	},
	"querySelectorAll": func(w *world, e *Element) (string, error) {
		found, err := e.QuerySelectorAll(w.selector())
		return w.names(found...), err
	},
	"closest": func(w *world, e *Element) (string, error) {
		found, err := e.Closest(w.selector())
		return w.names(found), err
	},
	"matches": func(w *world, e *Element) (string, error) {
		ok, err := e.Matches(w.selector())
		return fmt.Sprint(ok), err
	},

	"sections": func(w *world, _ *Element) (string, error) {
		return w.names(w.doc.GetElementByID("x"), w.doc.GetElementByID("v w"), w.doc.DocumentElement(), w.doc.Head(), w.doc.Body()), nil
	},
	"title": func(w *world, _ *Element) (string, error) { return w.doc.Title(), nil },
	"setTitle": func(w *world, _ *Element) (string, error) {
		w.doc.SetTitle(w.arg("", " a  b\n", "<x>"))
		return "", nil
	},

	"textBefore":      textWithNodes((*Text).Before),
	"textAfter":       textWithNodes((*Text).After),
	"textReplaceWith": textWithNodes((*Text).ReplaceWith),
	"textRemove": onText(func(_ *world, t *Text) (string, error) {
		t.Remove()
		return "", nil
	}),
	"textCloneNode": onText(func(w *world, t *Text) (string, error) {
		w.texts = append(w.texts, t.CloneNode())
		return "", nil
	}),
	"textSetTextContent": onText(func(_ *world, t *Text) (string, error) {
		t.SetTextContent("s&")
		return t.TextContent(), nil
	}),
	"textNavigate": onText(func(w *world, t *Text) (string, error) {
		return w.names(t.ParentElement(), t.NextElementSibling(), t.PreviousElementSibling()) +
			fmt.Sprintf(" %v %v", t.IsConnected(), t.IsEqualNode(w.texts[0])), nil
	}),
}

// classes adds one to three class names to the arguments, some of them invalid.
func (w *world) classes() []string {
	var classes []string
	for range 1 + w.IntN(3) {
		classes = append(classes, w.arg("a", "b", "c", "d", "a", "b", "c", "d", "a", "b", "", "a b"))
	}
	return classes
}

func optional(v string, ok bool) (string, error) { return fmt.Sprintf("%s|%v", v, ok), nil }

// show describes a tree in a way that doesn't depend on how HTML is written.
func show(n *html.Node) string {
	var b strings.Builder
	switch n.Type {
	case html.TextNode:
		return "T(" + n.Data + ")"
	case html.CommentNode:
		return "C(" + n.Data + ")"
	case html.DoctypeNode:
		return "D"
	case html.ElementNode:
		b.WriteString("<" + n.Data)
		for _, a := range n.Attr {
			b.WriteString(" " + a.Key + "=" + a.Val)
		}
		b.WriteString(">")
	}
	for c := range n.ChildNodes() {
		b.WriteString(show(c))
	}
	return b.String() + "/"
}
