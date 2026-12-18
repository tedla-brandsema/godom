package css_test

import (
	"fmt"
	"log"
	"strings"

	dom "github.com/tedla-brandsema/godom"
	"github.com/tedla-brandsema/godom/css"
	"golang.org/x/net/html"
)

func Example() {
	doc, err := html.Parse(strings.NewReader(
		`<nav><a href="/">Home</a><a class="external" href="https://go.dev">Go</a></nav><a href="/x">Other</a>`))
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range dom.FindNodes(doc, css.MustCompile("nav > a:not(.external)")) {
		fmt.Println(dom.Text(a))
	}
	// Output: Home
}

func ExampleCompileScoped() {
	doc, err := html.Parse(strings.NewReader(`<ul><li>1<ul><li>1.1</li></ul></li><li>2</li></ul>`))
	if err != nil {
		log.Fatal(err)
	}
	list := dom.FindNode(doc, dom.ByTag("ul"))
	match, err := css.CompileScoped(":scope > li", list)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(dom.FindNodes(list, match)), "of", len(dom.FindNodes(list, dom.ByTag("li"))))
	// Output: 2 of 3
}

func ExampleCompile() {
	_, err := css.Compile("a:hover")
	fmt.Println(err)
	// Output: css: invalid selector "a:hover": pseudo-class :hover is not supported at offset 2
}
