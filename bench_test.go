package dom

import (
	"fmt"
	"io"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// Run with: go test -run '^$' -bench . -benchmem
//
// Benchmarks named "baseline" do the same work with golang.org/x/net/html
// directly, to show what this package adds on top.

// benchPage returns the body of a page with the given number of articles, each
// of which is 14 nodes.
func benchPage(b *testing.B, articles int) *html.Node {
	b.Helper()
	var s strings.Builder
	s.WriteString("<main>")
	for i := range articles {
		fmt.Fprintf(&s, `<article id="a%d" class="post card wide"><h2 class="title">Title</h2>`+
			`<p>Some <b>bold</b> &amp; <a class="link external" href="/%d">linked</a> text</p>`+
			`<nav><a href="/next">Next</a></nav></article>`, i, i)
	}
	s.WriteString("</main>")
	return parseBench(b, s.String())
}

// parseBench parses s as an HTML document and returns its body element.
func parseBench(b *testing.B, s string) *html.Node {
	b.Helper()
	doc, err := html.Parse(strings.NewReader(s))
	if err != nil {
		b.Fatal(err)
	}
	return doc.LastChild.LastChild
}

// benchNested returns the innermost of a number of nested divs.
func benchNested(depth int) *html.Node {
	n := NewElement("div")
	for range depth {
		c := NewElement("div")
		n.AppendChild(c)
		n = c
	}
	return n
}

func Benchmark_FindNodes(b *testing.B) {
	for _, articles := range []int{10, 100, 1000} {
		body := benchPage(b, articles)
		run := func(name string, match Matcher) {
			b.Run(fmt.Sprintf("%s/articles=%d", name, articles), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					FindNodes(body, match)
				}
			})
		}
		b.Run(fmt.Sprintf("baseline/articles=%d", articles), func(b *testing.B) {
			b.ReportAllocs()
			var find func(n *html.Node, nodes []*html.Node) []*html.Node
			find = func(n *html.Node, nodes []*html.Node) []*html.Node {
				for c := n.FirstChild; c != nil; c = c.NextSibling {
					if c.Type == html.ElementNode && c.Data == "a" {
						nodes = append(nodes, c)
					}
					nodes = find(c, nodes)
				}
				return nodes
			}
			for b.Loop() {
				find(body, nil)
			}
		})
		run("ByTag", ByTag("a"))
		run("ByID", ByID("a5"))
		run("ByClass", ByClass("external"))
		run("tag_then_Inside", MatchAll(ByTag("a"), Inside(ByTag("nav"))))
		run("Inside_then_tag", MatchAll(Inside(ByTag("nav")), ByTag("a")))
	}
}

func Benchmark_FindNode(b *testing.B) {
	body := benchPage(b, 1000)
	for _, id := range []string{"a0", "a999"} {
		b.Run(id, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				FindNode(body, ByID(id))
			}
		})
	}
}

func Benchmark_Walk(b *testing.B) {
	body := benchPage(b, 1000)
	b.ReportAllocs()
	for b.Loop() {
		Walk(body, func(*html.Node) bool { return true })
	}
}

// Depth must not matter here, as a node without children needs no cycle check.
func Benchmark_MoveNode(b *testing.B) {
	for _, depth := range []int{10, 100, 1000} {
		parent := benchNested(depth)
		for range 3 {
			parent.AppendChild(NewElement("p"))
		}
		b.Run(fmt.Sprintf("baseline/depth=%d", depth), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				n := parent.LastChild
				parent.RemoveChild(n)
				parent.InsertBefore(n, parent.FirstChild)
			}
		})
		b.Run(fmt.Sprintf("MoveNode/depth=%d", depth), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				MoveNode(parent, parent.LastChild, parent.FirstChild)
			}
		})
	}
}

func Benchmark_MoveChildren(b *testing.B) {
	for _, depth := range []int{10, 100, 1000} {
		parent := benchNested(depth)
		src, dst := NewElement("div"), NewElement("div")
		AppendNodes(parent, src, dst)
		for range 1000 {
			src.AppendChild(NewElement("p"))
		}
		b.Run(fmt.Sprintf("baseline/children=1000/depth=%d", depth), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for src.FirstChild != nil {
					c := src.FirstChild
					src.RemoveChild(c)
					dst.AppendChild(c)
				}
				src, dst = dst, src
			}
		})
		b.Run(fmt.Sprintf("MoveChildren/children=1000/depth=%d", depth), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				MoveChildren(dst, src)
				src, dst = dst, src
			}
		})
	}
}

func Benchmark_classes(b *testing.B) {
	n := NewElement("p")
	SetAttr(n, "class", "post card wide")
	b.Run("HasClass", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			HasClass(n, "wide")
		}
	})
	b.Run("AddClass_present", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			AddClass(n, "wide")
		}
	})
	b.Run("AddClass_RemoveClass", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			AddClass(n, "new")
			RemoveClass(n, "new")
		}
	})
}

func Benchmark_attrs(b *testing.B) {
	n := parseBench(b, `<svg><use id="x" class="y" xlink:href="#a"></use></svg>`).FirstChild.FirstChild
	for _, name := range []string{"class", "xlink:href", "missing"} {
		b.Run("Attr/"+name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				Attr(n, name)
			}
		})
	}
	b.Run("SetAttr", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			SetAttr(n, "class", "z")
		}
	})
}

func Benchmark_render(b *testing.B) {
	body := benchPage(b, 1000)
	b.Run("baseline_discard", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if err := html.Render(io.Discard, body); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("baseline_strings.Builder", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var s strings.Builder
			if err := html.Render(&s, body); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("RenderNode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := RenderNode(body); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("InnerHTML", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := InnerHTML(body); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func Benchmark_SetInnerHTML(b *testing.B) {
	s, err := InnerHTML(benchPage(b, 100))
	if err != nil {
		b.Fatal(err)
	}
	n := NewElement("div")
	b.Run("baseline_ParseFragment", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if _, err := html.ParseFragment(strings.NewReader(s), n); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("SetInnerHTML", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if err := SetInnerHTML(n, s); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func Benchmark_CloneDeep(b *testing.B) {
	body := benchPage(b, 1000)
	b.ReportAllocs()
	for b.Loop() {
		CloneDeep(body)
	}
}

func Benchmark_Text(b *testing.B) {
	body := benchPage(b, 1000)
	b.ReportAllocs()
	for b.Loop() {
		Text(body)
	}
}

// Moving a node that has children to another parent checks all of that parent's
// ancestors, so here depth does matter.
func Benchmark_MoveNode_withChildren(b *testing.B) {
	for _, depth := range []int{10, 100, 1000} {
		p := benchNested(depth)
		x, y, n := NewElement("div"), NewElement("div"), NewElement("p")
		AppendNodes(p, x, y)
		AppendNodes(n, NewText("a"))
		b.Run(fmt.Sprintf("depth=%d", depth), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				MoveNode(x, n, nil)
				x, y = y, x
			}
		})
	}
}
