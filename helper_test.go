package dom

import (
	_ "embed"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

//go:embed test/index.html
var idxHTML string

func Test_RenderNode(t *testing.T) {
	r := strings.NewReader(idxHTML)
	n, err := html.Parse(r)
	if err != nil {
		t.Error(err)
	}

	o, err := RenderNode(n)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(o)
}
