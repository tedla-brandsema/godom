package dom

import "testing"

func Test_attrs(t *testing.T) {
	body := parseBody(t, `<input disabled value="a">`)
	n := body.FirstChild

	if v, ok := GetAttr(n, "disabled"); v != "" || !ok {
		t.Errorf("empty attribute: got %q, %v", v, ok)
	}
	if v, ok := GetAttr(n, "id"); v != "" || ok {
		t.Errorf("missing attribute: got %q, %v", v, ok)
	}

	SetAttr(n, "value", "b")
	SetAttr(n, "id", "x")
	RemoveAttr(n, "disabled")
	RemoveAttr(n, "missing")
	assertRender(t, n, `<input value="b" id="x"/>`)

	GetAttr(nil, "a")
	SetAttr(nil, "a", "b")
	RemoveAttr(nil, "a")
}

func Test_attrs_namespace(t *testing.T) {
	body := parseBody(t, `<svg><use xlink:href="#a"></use></svg>`)
	use := body.FirstChild.FirstChild

	if _, ok := GetAttr(use, "href"); ok {
		t.Error("href matched xlink:href")
	}
	SetAttr(use, "xlink:href", "#b")
	SetAttr(use, "href", "#c")
	assertRender(t, use, `<use xlink:href="#b" href="#c"></use>`)
	RemoveAttr(use, "xlink:href")
	assertRender(t, use, `<use href="#c"></use>`)
}

func Test_SetAttr_invalid(t *testing.T) {
	n := elem("a")
	for _, name := range []string{"", "a b", "a=b", "a>", "a/b", `a"`, "a\n"} {
		assertOK(t, SetAttr(n, name, "x"), false)
	}
	assertOK(t, SetAttr(nil, "id", "x"), false)
	assertOK(t, SetAttr(parseBody(t, "text").FirstChild, "id", "x"), false)
	assertRender(t, n, "<a></a>")
}
