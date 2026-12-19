package main

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"golang.org/x/net/html"
)

func main() {
	doc, err := html.Parse(strings.NewReader("<p>Hello</p>"))
	if err != nil {
		log.Fatal(err)
	}

	p := dom.FindNode(doc, dom.ByTag("p"))
	if p == nil {
		log.Fatal("missing paragraph")
	}
	dom.SetText(p, "1 < 2")
	dom.SetAttr(p, "class", "note")
	if !dom.WrapNode(p, dom.NewElement("div")) {
		log.Fatal("cannot wrap paragraph")
	}

	result, err := dom.RenderNode(doc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
