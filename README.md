# godom

Find, edit and render HTML in Go. Use Go predicates, CSS selectors or
browser-style DOM methods on the same [HTML tree](https://pkg.go.dev/golang.org/x/net/html).

[Overview](docs/index.md) · [Learn](docs/learn.md) · [Reference](docs/reference.md) · [Cookbook](docs/cookbook.md) · [Architecture](docs/architecture.md)

## Install

```sh
go get github.com/tedla-brandsema/godom@v0.2.1
```

The root package is named `dom`. See the [selector reference](docs/reference.md#css-selectors)
for features available only on `main` and the [changelog](CHANGELOG.md) for release history.

## Usage

The root package works directly on `golang.org/x/net/html` nodes.
Run `go run ./examples/render` in a checkout, or save this program in
a module with godom installed.

<!-- render -->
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
```
<!-- end -->

The parser supplies the document structure. `SetText` stores the literal
less-than sign. Rendering the entire document escapes it in the paragraph.

<!-- rendered -->
```text
<html><head></head><body><div><p class="note">1 &lt; 2</p></div></body></html>
```
<!-- end -->

For a [custom Go predicate](docs/cookbook.md#mark-external-links), combine
your own function with `dom.ByTag`. To try the optional CSS and browser
APIs together, run `go run ./examples/navigation` and [follow the edits](docs/learn.md).

### CSS selectors

Use `css.Compile` for a selector supplied at runtime. `MustCompile` panics
on invalid input. See [supported selectors](docs/reference.md#css-selectors).

### For those who know the DOM from JavaScript

Start with `webdom.Parse` and `QuerySelector`. The [badge recipe](docs/cookbook.md#add-a-badge-after-a-link)
shows how to create and insert an element.

### Untrusted input

This package does not sanitize. Text and attribute values are escaped when
rendered, but that doesn't make every value safe: a link can still point to a
`javascript:` URL, and text inside `script` and `style` elements is not escaped.
`SetInnerHTML` adds whatever markup it is given, including scripts.
If you handle untrusted input, sanitize the rendered output.

## Development

Run `go test -race -count=1 ./...` to check the packages, examples and guides.
After changing an example, run `go test ./docs -run TestPublishedExamples -update`
and review the Markdown diff. The expected output lives with the Go examples.

```sh
go test ./...                                # tests
go test -run '^$' -bench . -benchmem ./...   # benchmarks
go test -tags firefox ./css ./webdom         # comparison with a real browser
```

The last one needs Firefox. It runs random selectors and method calls in both
this module and Firefox, and compares the results. Add `-args -seed 2` for other
random data.

## License

[MIT](LICENSE)
