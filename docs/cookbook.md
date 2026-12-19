# Cookbook

These excerpts come from Go examples. Run `go test -run Example ./...`
to check their output. Each source link includes the imports and any helpers.

## Mark external links

The [root package examples](../example_test.go) use `parse` to get the body
and `printHTML` to print its contents. This rule marks any link with an
HTTPS prefix. For a site that also uses absolute internal URLs, compare
hosts in the predicate instead.

<!-- external -->
```go
body := parse(`<p>See <a href="https://go.dev">Go</a> and <a href="/about">about</a>.</p>`)

external := func(n *html.Node) bool {
	href, _ := dom.Attr(n, "href")
	return strings.HasPrefix(href, "https://")
}
for _, a := range dom.FindNodes(body, dom.MatchAll(dom.ByTag("a"), external)) {
	dom.AddClass(a, "external")
	dom.InsertAfter(dom.NewText(" (external)"), a)
}

printHTML(body)
// Output: <p>See <a href="https://go.dev" class="external">Go</a> (external) and <a href="/about">about</a>.</p>
```
<!-- end -->

## Reorder a list

Move an existing node without detaching it first. The second move would
put the entire list inside one of its items. The [move example](../example_test.go)
checks the result of both attempts.

<!-- move -->
```go
list := dom.FirstElement(parse(`<ul><li>1</li><li>2</li><li>3</li></ul>`))

// Move the last item to the front.
fmt.Println(dom.MoveNode(list, list.LastChild, list.FirstChild))
printHTML(list)

// A node can't be moved into itself.
fmt.Println(dom.MoveNode(list.FirstChild, list, nil))
// Output:
// true
// <li>3</li><li>1</li><li>2</li>
// false
```
<!-- end -->

## Exclude external links

The [selector example](../css/example_test.go) checks the class on the
anchor itself. The last link also lacks that class, but it is outside the menu.

<!-- exclude -->
```go
doc, err := html.Parse(strings.NewReader(
	`<nav><a href="/">Home</a><a class="external" href="https://go.dev">Go</a></nav><a href="/x">Other</a>`))
if err != nil {
	log.Fatal(err)
}
for _, a := range dom.FindNodes(doc, css.MustCompile("nav > a:not(.external)")) {
	fmt.Println(dom.Text(a))
}
// Output: Home
```
<!-- end -->

## Add a badge after a link

Create the badge in the document and insert it as a sibling. This
[webdom example](../webdom/example_test.go) controls its input. For an
arbitrary document, check `link == nil` before calling `ClassList`.

<!-- badge -->
```go
doc, err := webdom.Parse(strings.NewReader(`<nav><a href="/">Home</a></nav>`))
if err != nil {
	log.Fatal(err)
}
link, err := doc.QuerySelector("nav > a")
if err != nil {
	log.Fatal(err) // invalid selector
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
```
<!-- end -->

## Give a table a scrolling container

In the [dom examples](../example_test.go), `parse` returns the body and
`printHTML` prints its inner HTML. Wrapping keeps the original table node
and its position among the body's children.

<!-- wrap -->
```go
body := parse(`<table></table>`)
wrapper := dom.NewElement("div")
dom.SetAttr(wrapper, "class", "scroll")
dom.WrapNode(dom.FindNode(body, dom.ByTag("table")), wrapper)
printHTML(body)
// Output: <div class="scroll"><table></table></div>
```
<!-- end -->

## Count only the outer list items

**Unreleased on main.** The [scoped matcher](../css/example_test.go)
binds `:scope` to the outer list. The inner item has a different parent.
In v0.2.1, filter `dom.ChildElements(list)` with `dom.ByTag("li")` instead.

<!-- scope -->
```go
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
```
<!-- end -->

[Overview](index.md) · [Selector support](reference.md#css-selectors)
