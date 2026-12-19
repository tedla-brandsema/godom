package docs_test

import (
	"strings"
	"testing"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"github.com/tedla-brandsema/godom/webdom"
)

func TestTemplateBoundary(t *testing.T) {
	doc, err := webdom.Parse(strings.NewReader(`<body><template><a>Draft</a></template><a>Live</a>`))
	if err != nil {
		t.Fatal(err)
	}
	all := dom.FindNodes(doc.HTMLNode(), css.MustCompile("a"))
	visible, err := doc.QuerySelectorAll("a")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || len(visible) != 1 {
		t.Fatalf("dom found %d, webdom found %d, want 2 and 1", len(all), len(visible))
	}
	if dom.Text(all[0]) != "Draft" || dom.Text(all[1]) != "Live" || visible[0].HTMLNode() != all[1] || webdom.AsElement(all[1]) != visible[0] {
		t.Fatal("expected the same Live anchor through both APIs")
	}
}

func TestTemplatePredicate(t *testing.T) {
	doc, err := webdom.Parse(strings.NewReader(`<body><template><a>Draft</a></template>`))
	if err != nil {
		t.Fatal(err)
	}
	template, err := doc.QuerySelector("template:has(a)")
	if err != nil || template == nil {
		t.Fatalf("expected a matching template, got %v, %v", template, err)
	}
	link, err := doc.QuerySelector("a")
	if err != nil || link != nil {
		t.Fatalf("expected no anchor, got %v, %v", link, err)
	}
}

func TestEditIdentity(t *testing.T) {
	doc, err := webdom.Parse(strings.NewReader(`<nav><a>Docs</a></nav><aside></aside>`))
	if err != nil {
		t.Fatal(err)
	}
	links, err := doc.QuerySelectorAll("nav a")
	if err != nil || len(links) != 1 {
		t.Fatalf("expected one link, got %v, %v", links, err)
	}
	link := links[0].HTMLNode()
	original := link.FirstChild
	copyOfLink := dom.CloneDeep(link)
	aside := dom.FindNode(doc.HTMLNode(), dom.ByTag("aside"))
	if !dom.MoveNode(aside, link, nil) || !dom.SetText(link, "Docs & API") {
		t.Fatal("edit refused")
	}
	if original.Parent != nil || dom.Text(copyOfLink) != "Docs" {
		t.Fatal("old text must detach and clone must be independent")
	}
	now, err := doc.QuerySelectorAll("nav a")
	if err != nil || len(now) != 0 || links[0].HTMLNode().Parent != aside || links[0].TextContent() != "Docs & API" {
		t.Fatal("earlier query must retain the moved node and show its new text")
	}
}
