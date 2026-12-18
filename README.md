# godom

Helpers for working with HTML node trees from
[`golang.org/x/net/html`](https://pkg.go.dev/golang.org/x/net/html).

## Install

```sh
go get github.com/tedla-brandsema/godom
```

## Usage

The package is named `dom`. `RenderNode` renders a node and its descendants to
a string:

```go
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

	s, err := dom.RenderNode(doc)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s)
	// <html><head></head><body><p>Hello</p></body></html>
}
```

A nil node renders as an empty string.

## License

[MIT](LICENSE)
