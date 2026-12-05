---
title: Contributing
weight: 7
---

Pull requests are welcome. See
[Planned Features]({{< relref "/docs/_index.md#planned-features" >}}) for
ideas.

[CONTRIBUTING.md](https://github.com/jstewart/jstlogger/blob/main/CONTRIBUTING.md)
explains how to report bugs, propose features, build and test jstlogger,
and prepare a pull request, including the rules for AI-assisted pull
requests. Report security problems privately, as described in
[SECURITY.md](https://github.com/jstewart/jstlogger/blob/main/SECURITY.md).

## Editing these docs

The pages are Markdown files under
[`docs/content`](https://github.com/jstewart/jstlogger/tree/main/docs/content),
and each page has an "Edit this page" link. To preview the site locally,
install [Hugo](https://gohugo.io/installation/) and Go, then run:

```sh
just docs   # serves the site at http://localhost:1313/jstlogger/
```

The site is published to GitHub Pages when a change to `docs/` reaches
`main`.

## License

jstlogger is released under the
[MIT License](https://github.com/jstewart/jstlogger/blob/main/LICENSE).

The DXCC country data is AD1C's
[Big CTY](https://www.country-files.com/big-cty/) file, distributed under
the terms in
[`internal/dxcc/cty-copyright.txt`](https://github.com/jstewart/jstlogger/blob/main/internal/dxcc/cty-copyright.txt).
