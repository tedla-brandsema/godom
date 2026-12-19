# Quickstart

Mark the current page in a navigation menu without changing a second
link to the same page in the footer.

## Introduction

Suppose your site generator puts the same navigation menu on every
page. On the documentation page, you want a reader using a screen
reader to know that **Docs** is the current item. The menu link needs
the attribute `aria-current="page"`. The footer has its own Docs link
and should stay as it is.

The two links have identical markup. Replacing every occurrence would
mark both. Replacing the first would depend on the order in which the
site generator lays out the page. What distinguishes them is where
they appear in the HTML.

The program below uses the root package, `dom`, to look for a link
whose destination matches the current page and whose ancestors include
a navigation menu. It checks that exactly one link qualifies before
editing anything. It prints the result in your terminal. It doesn't
change a file or contact a website.

### Prerequisites

You'll need a plain-text editor, [Go 1.26 or newer](https://go.dev/doc/install)
and internet access for the initial download. It helps to recognize
an HTML link and its `href` attribute. You can run the program on
Windows, macOS or Linux without a browser, a web server or a copy of
the godom repository.

#### Prepare a working folder

1. Create an empty folder called `godom-demo` in your file manager.
   For a cookbook recipe, use a fresh folder for that recipe instead.
2. Open a terminal in the folder.

   - **Windows**. Open the folder in File Explorer. Click the address
     bar, type `powershell` and press Enter.
   - **macOS**. Press Command-Space, type `Terminal` and press Return.
     Type `cd` and a space, drag the folder from Finder into Terminal
     and press Return.
   - **Linux**. Right-click the background of the folder and choose
     **Open in Terminal**. If that option is missing, open Terminal,
     type `cd` and a space, drag the folder into Terminal and press Enter.

3. Run these commands one line at a time.

```sh
pwd
ls
go version
```

Check that `pwd` ends in your new folder's name and `ls` shows no files.
If you see another project, open the new folder again before proceeding.
If `go` is missing or the version is older than `go1.26`, [install Go](https://go.dev/doc/install),
reopen the terminal in this folder and repeat the checks.

#### Add godom to your program

Create a Go module to record your program's dependencies. Then download
the published version of godom.

```sh
go mod init example.com/godom-demo
go get github.com/tedla-brandsema/godom@v0.2.1
ls
```

Check for `go.mod` and `go.sum`. Go also downloads `golang.org/x/net`,
which provides the HTML parser. If the download fails, check your
connection and repeat the `go get` command.

If you came here from a [cookbook recipe](cookbook.md#find-an-example),
return to it now. Otherwise run the remaining commands from this folder.

## Choose the link

`html.Parse` turns the markup into a tree of nodes. A node can represent
an element, a piece of text or the document itself. A **matcher** is a
Go function that answers a yes-or-no question about one node.

For the documentation page, `dom.MatchAll` combines three questions.
Every answer must be yes.

| Candidate | Is it an anchor? | Is its destination `/docs`? | Is it inside `nav`? |
| --- | --- | --- | --- |
| Home in the menu | Yes | No | Yes |
| Docs in the menu | Yes | Yes | Yes |
| Docs in the footer | Yes | Yes | No |

`FindNodes` gives you the matching nodes in the original document.
Changing the attribute on the one match changes that document.

## Run the example

**Step 1.** Copy the complete program below into a plain-text editor
and save it as `main.go` beside `go.mod`. The two lines of HTML in
`page` are the entire input. Go imports the module root as `dom`. The
`html` package supplies the parser.

<!-- current -->
```go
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
```
<!-- end -->

**Step 2.** In your terminal, check the filename and run the program.

```sh
ls
go run main.go
```

If Go can't find the file, check `pwd` and `ls`. Make sure `main.go`
is in the same folder as `go.mod`. If the editor added `.txt`, rename
`main.go.txt` to `main.go` and repeat the command.

## Check the result

<!-- current-result -->
```text
<nav><a href="/">Home</a><a href="/docs" aria-current="page">Docs</a></nav>
<footer><a href="/docs">Docs</a></footer>
```
<!-- end -->

Only the first line contains `aria-current="page"`. The footer still
has its original link. The parser supplied a document with a body, and
`InnerHTML` printed the contents of that body. Use [RenderNode](reference.md#text-and-html)
on the document if you need the surrounding markup too.

## Try changing the rule

Which link should carry the attribute on the home page?

1. Change only `const current = "/docs"` to `const current = "/"`.
   Save and run `go run main.go` again. The attribute moves to Home.
   Both Docs links keep their original markup.
2. Try `const current = "/docs/"` with a trailing slash. Save and run
   again. Look for `expected one menu link for "/docs/", got 0`.
   The program stops before printing any HTML. `ByAttrVal` compares
   the exact string in the attribute.
3. Restore `const current = "/docs"`, save and rerun. You should get
   the original two lines again.

Each run starts with a fresh copy of the input. If you reuse an
already marked menu, remove the old marker before assigning a new one.

[Try a CSS selector](cookbook.md#choose-a-direct-link) to distinguish
a menu item from a nested help link, or [follow the edit through the tree](architecture.md).
When you're finished, you can remove the demo folder. Go keeps its
downloaded modules for reuse.
