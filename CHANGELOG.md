# Changelog

Notable changes to this project are listed here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/). Until v1.0.0, minor versions can
contain breaking changes, which are marked as such.

## [Unreleased]

### Added

- A [Quickstart](docs/learn.md) that uses the root package to mark the
  current page without changing an identical footer link.
- [Guides](docs/index.md) with runnable cookbook programs, checked output,
  diagrams of edits to a shared tree and a selector reference by version.

- More selectors, in both `css` and `webdom`:
  - Logic: `:is()`, `:where()` and `:has()`
  - Position: `:root`, `:scope`, `:empty`, `:only-child`, `:nth-last-child()`,
    `:first-of-type`, `:last-of-type`, `:only-of-type`, `:nth-of-type()` and
    `:nth-last-of-type()`
  - Forms: `:checked`, `:disabled`, `:enabled`, `:required` and `:optional`
- `css.CompileScoped`, which sets the element that `:scope` matches.

### Fixed

- `css` accepts attribute flags that are written with an escape, as browsers do.

## [0.2.1] - 2026-12-18

### Changed

- Go 1.26 is enough now, instead of Go 1.27.1.

## [0.2.0] - 2026-12-18

### Added

- Package `css`, which compiles CSS selectors to matchers: `css.Compile` and
  `css.MustCompile`.
- Package `webdom`, which offers the DOM with types and methods named after those
  in the browser.

### Fixed

- `SetInnerHTML` on a `head` element no longer drops text and elements that don't
  belong there, such as paragraphs. Browsers keep them too.

## [0.1.0] - 2026-12-18

First release: helpers for working with HTML node trees from
`golang.org/x/net/html`.

### Added

- Finding nodes: `FindNode`, `FindNodes`, `Closest` and `Walk`.
- Matchers to search with: `ByTag`, `ByID`, `ByClass`, `ByAttr`, `ByAttrVal`,
  `MatchAll` and `Inside`. Any `func(*html.Node) bool` works as a `Matcher`.
- Stepping through elements without text and comments: `ChildElements`,
  `FirstElement`, `LastElement`, `NextElement` and `PrevElement`.
- Moving and removing nodes: `MoveNode`, `MoveChildren`, `InsertBefore`,
  `InsertAfter`, `PrependNodes`, `AppendNodes`, `ReplaceNode`, `WrapNode`,
  `UnwrapNode`, `RemoveNode`, `RemoveChildren` and `Contains`.
- Reading and changing attributes and classes: `Attr`, `SetAttr`, `RemoveAttr`,
  `HasClass`, `AddClass` and `RemoveClass`.
- Reading and changing content: `Text`, `SetText`, `InnerHTML` and
  `SetInnerHTML`.
- Creating nodes: `NewElement`, `NewText`, `CloneShallow` and `CloneDeep`.
- Rendering nodes to a string: `RenderNode`.

[Unreleased]: https://github.com/tedla-brandsema/godom/compare/v0.2.1...HEAD
[0.2.1]: https://github.com/tedla-brandsema/godom/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/tedla-brandsema/godom/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/tedla-brandsema/godom/releases/tag/v0.1.0
