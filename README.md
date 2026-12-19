# godom

Find, edit and render HTML in Go. Use a page's structure to select
the elements you need, even when the same text or link appears in
several places.

The root package, `dom`, works directly on [HTML nodes](https://pkg.go.dev/golang.org/x/net/html).
It can search and change a document on its own. Add `css` if you
prefer CSS selectors or `webdom` for familiar browser-style methods.
All three work on the same tree.

[Overview](docs/index.md) · [Quickstart](docs/learn.md) · [Architecture](docs/architecture.md) · [Cookbook](docs/cookbook.md) · [API reference](docs/reference.md)

## Install

With Go 1.26 or newer, run this command in the folder containing your
program's `go.mod`. Starting from an empty folder? [Follow the Quickstart](docs/learn.md)
to mark the current page in a navigation menu.

```sh
go get github.com/tedla-brandsema/godom@v0.2.1
```

The root package is named `dom`. See the [selector reference](docs/reference.md#css-selectors)
for features available only on `main` and the [changelog](CHANGELOG.md) for release history.

## Usage

This example turns a placeholder paragraph into a note containing the
comparison `1 < 2`. Give the renderer the literal text so it can escape
the less-than sign when writing HTML.

In a checkout, run `go run ./examples/render` from the repository root.
In a [fresh Go module](docs/learn.md#prepare-a-working-folder), follow
the setup through `go get`. Save [main.go](https://raw.githubusercontent.com/tedla-brandsema/godom/d6c31de4f93127f513b1d9945161c55eab4c5051/examples/render/main.go)
or the program below beside `go.mod` and run `go run main.go`.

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
APIs together, [follow the navigation example](docs/cookbook.md#choose-a-direct-link).

### CSS selectors

Use `css.Compile` for a selector supplied at runtime. `MustCompile` panics
on invalid input. See [supported selectors](docs/reference.md#css-selectors).

### For those who know the DOM from JavaScript

Start with `webdom.Parse` and `QuerySelector`. The [badge recipe](docs/cookbook.md#add-a-badge-after-a-link)
shows how to create and insert an element.

### Untrusted input

godom does not sanitize HTML. A rendered link can still contain a
`javascript:` URL. Raw text in `script` and `style` elements has special
rules. See [handling untrusted input](docs/reference.md#untrusted-input)
before accepting markup from other people.

## Development

Run `go test -race -count=1 ./...` to check the packages, examples and guides.
After changing an example, run `go test ./docs -run TestPublishedExamples -update`
and review the Markdown diff. The expected output lives with the Go examples.
The documentation tests turn selected examples in `example_test.go`,
`css/example_test.go` and `webdom/example_test.go` into complete programs
and check their output. The other programs live in `examples/`.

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
