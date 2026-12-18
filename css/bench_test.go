package css

import (
	"fmt"
	"strings"
	"testing"

	dom "github.com/tedla-brandsema/godom"
)

func Benchmark_Compile(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		MustCompile("nav > a.external[href^='https']:not(:first-child)")
	}
}

func Benchmark_FindNodes(b *testing.B) {
	doc := parse(b, "<main>"+strings.Repeat(`<article class="post card"><h2>Title</h2>`+
		`<p>Some <b>bold</b> and <a class="link external" href="/">linked</a> text</p>`+
		`<nav><a href="/next">Next</a></nav></article>`, 1000)+"</main>")
	b.Run("baseline_ByTag", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			dom.FindNodes(doc, dom.ByTag("a"))
		}
	})
	for _, s := range []string{"a", "a.external", "nav a", "nav > a", "article h2 + p a[href]",
		"article:has(a)", "article:has(> p > b)", "article:has(video)", ":has(video)", "h2:has(+ p)"} {
		match := MustCompile(s)
		b.Run(s, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				dom.FindNodes(doc, match)
			}
		})
	}
}

// The position of an element is counted anew each time, so the cost per element
// grows with the number of siblings.
func Benchmark_nthChild(b *testing.B) {
	match := MustCompile("li:nth-child(odd)")
	for _, n := range []int{10, 100, 1000} {
		doc := parse(b, "<ul>"+strings.Repeat("<li>a</li>", n))
		b.Run(fmt.Sprintf("siblings=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				dom.FindNodes(doc, match)
			}
		})
	}
}
