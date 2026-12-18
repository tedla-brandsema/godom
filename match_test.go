package dom

import "testing"

func Test_Inside(t *testing.T) {
	body := parseBody(t, `<nav id="1"><p><a id="2"></a></p><nav id="3"><a id="4"></a></nav></nav><a id="5"></a>`)
	inNav := Inside(ByTag("nav"))

	// Link 4 is inside two navs, but must be found once.
	assertNames(t, "2 4", FindNodes(body, MatchAll(ByTag("a"), inNav))...)
	// A node isn't inside itself, so the outer nav doesn't match.
	assertNames(t, "3", FindNodes(body, MatchAll(ByTag("nav"), inNav))...)
	// Ancestors above the search root count.
	p := FindNode(body, ByTag("p"))
	assertNames(t, "2", FindNodes(p, inNav)...)
	assertNames(t, "4", FindNodes(body, MatchAll(ByTag("a"), Inside(MatchAll(ByTag("nav"), inNav))))...)

	assertOK(t, inNav(nil), false)
	assertOK(t, inNav(elem("a")), false)
}
