package main

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"github.com/tedla-brandsema/godom/webdom"
)

const menu = `<nav><a>Home</a><a href="/docs">Docs</a><span><a href="/help">Help</a></span></nav>`

func main() {
	doc, err := webdom.Parse(strings.NewReader(menu))
	if err != nil {
		log.Fatal(err)
	}

	links := dom.FindNodes(doc.HTMLNode(), css.MustCompile("nav > a[href]"))
	if len(links) != 1 {
		log.Fatalf("expected one direct link, got %d", len(links))
	}
	link := webdom.AsElement(links[0])
	if err := link.ClassList().Add("active"); err != nil {
		log.Fatal(err)
	}
	dom.SetText(links[0], "Docs & API")

	result, err := doc.Body().InnerHTML()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
