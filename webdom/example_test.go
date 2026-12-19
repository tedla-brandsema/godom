package webdom_test

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/tedla-brandsema/godom/webdom"
)

func Example() {
	doc, err := webdom.Parse(strings.NewReader(`<nav><a href="/">Home</a></nav>`))
	if err != nil {
		log.Fatal(err)
	}
	link, err := doc.QuerySelector("nav > a")
	if err != nil {
		log.Fatal(err) // invalid selector
	}

	if link == nil {
		log.Fatal("missing menu link")
	}

	badge := doc.CreateElement("b")
	err = errors.Join(
		link.ClassList().Add("active"),
		badge.SetTextContent("new"),
		link.After(badge),
	)
	if err != nil {
		log.Fatal(err)
	}

	s, err := doc.Body().InnerHTML()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s)
	// Output: <nav><a href="/" class="active">Home</a><b>new</b></nav>
}
