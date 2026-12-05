---
title: Building from source
weight: 2
---

Most people should
[download a release]({{< relref "/docs/getting-started/download.md" >}}).
Build from source if you want the latest unreleased changes or plan to
work on jstlogger.

## Requirements

- **Go 1.27.4.** The version is pinned in `.tool-versions`, so
  [asdf](https://asdf-vm.com) and [mise](https://mise.jdx.dev) pick it up
  automatically.
- **[just](https://github.com/casey/just)** (optional), for the project's
  shortcuts.
- A terminal with color support.

## Build and run

Clone the repository, then from inside it:

{{< tabs >}}

{{< tab name="just" >}}
```sh
just run       # build, then start jstlogger
just install   # install jstlogger into your Go bin directory
```
{{< /tab >}}

{{< tab name="Go" >}}
```sh
go build -o jstlogger .
./jstlogger
```

Or run it without keeping a binary: `go run .`
{{< /tab >}}

{{< /tabs >}}

jstlogger opens full-screen in your terminal. Press `q` to quit.
