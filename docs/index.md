# godom overview

Start with the HTML tree you have. If your parser already gave you an
`*html.Node`, you can search and edit it immediately. If you have an
`io.Reader` and prefer DOM methods, `webdom.Parse` gives you a document.

| I want to… | Start here |
| --- | --- |
| Parse and render a document with only the root package | [Usage](../README.md#usage) |
| Find a link, edit its label and print the result | [Learn](learn.md) |
| Look up a function or check a selector against my version | [Reference](reference.md) |
| Exclude links, add a badge, wrap a table or query a nested list | [Cookbook](cookbook.md) |
| Understand which nodes a query sees and where a change lands | [Architecture](architecture.md) |

## Choosing a package

- **dom** works directly on `*html.Node`. For a single ID, use `dom.ByID`
  with `dom.FindNode`. For a rule specific to your application, pass a Go predicate.
- **css** compiles a selector into the same kind of predicate. Compile once
  and reuse it across documents when the rule stays the same.
- **webdom** gives you methods such as `QuerySelector` and `ClassList`.
  Use `HTMLNode()` to hand the result to a Go helper.

[Install godom](../README.md#install) · [Release history](../CHANGELOG.md)
