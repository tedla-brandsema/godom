# godom overview

godom helps Go programs find, read and change HTML by the structure of
the page. You can work directly with the tree your parser already produced.

## Introduction

A page can repeat the same text and links in several places. A change
that belongs in one section can easily reach another if you search
for the words alone. Even a small change in formatting can break code
that relies on a particular spelling of the markup.

With godom, you describe what matters about an element. You can identify
it by its attributes, its position among other elements or the section
it belongs to. The same search can collect information for another
program or give you the exact nodes to edit.

The root package, **dom**, works directly on Go's parsed HTML nodes.
It can search, move, copy and edit parts of a document, then turn the
result back into HTML. You can keep using your existing parser and
pass the same nodes between the different parts of your program.

## Choosing a package

Start with **dom** if you want to express your rules in Go. It works
on its own. Two optional packages give you other ways to work with
the same document.

- **css** lets you use CSS selectors where you would otherwise write
  a Go matching function. You can reuse a selector across documents.
- **webdom** gives you methods familiar from the browser's Document
  Object Model. You can switch between those methods and the root
  package without copying the document.

All three work on the HTML you supply. They don't load a site, execute
its JavaScript or calculate how the page will look in a browser.

## Where to go next

- [Quickstart](learn.md) shows how to change one menu link while leaving an identical link in the footer alone.
- [Architecture](architecture.md) explains how searches and edits share the same tree and when to make a copy.
- [Cookbook](cookbook.md) has runnable examples for filtering links, moving items and wrapping content.
- [API reference](reference.md) covers the operations, their failure modes and which selectors your version supports.
