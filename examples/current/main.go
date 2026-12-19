package main

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

const page = `<nav><a href="/">Home</a><a href="/docs">Docs</a></nav>
<footer><a href="/docs">Docs</a></footer>`

const current = "/docs"

func main() {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		log.Fatal(err)
	}

	links := dom.FindNodes(doc, dom.MatchAll(
		dom.ByTag("a"),
		dom.ByAttrVal("href", current),
		dom.Inside(dom.ByTag("nav")),
	))
	if len(links) != 1 {
		log.Fatalf("expected one menu link for %q, got %d", current, len(links))
	}
	if !dom.SetAttr(links[0], "aria-current", "page") {
		log.Fatal("could not mark the current page")
	}

	body := dom.FindNode(doc, dom.ByTag("body"))
	result, err := dom.InnerHTML(body)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
