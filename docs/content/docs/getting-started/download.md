---
title: Download a release
weight: 1
---

Prebuilt binaries for macOS, Linux and Windows, on both Intel/AMD (`amd64`)
and ARM (`arm64`), are on the
[releases page](https://github.com/jstewart/jstlogger/releases). Download
the archive for your system, `.tar.gz` for macOS and Linux or `.zip` for
Windows, unpack it, and put `jstlogger` somewhere on your `PATH`:

```sh
tar -xzf jstlogger_0.1.0_darwin_arm64.tar.gz
mv jstlogger ~/.local/bin/    # or any directory on your PATH
jstlogger --version
```

Each release also has a `checksums.txt`; to check a download against it,
run `shasum -a 256 -c checksums.txt --ignore-missing` (or
`sha256sum -c --ignore-missing checksums.txt` on Linux) in the download
directory.

**macOS:** the binaries aren't signed or notarized, so Gatekeeper blocks
the first run ("cannot be opened because the developer cannot be
verified"). Either clear the quarantine flag the browser set:

```sh
xattr -d com.apple.quarantine jstlogger
```

or right-click the file in Finder, choose **Open**, and confirm. Either
way, you only need to do it once.

With Go installed (see
[Requirements]({{< relref "/docs/getting-started/building.md#requirements" >}})),
you can instead build and install the latest release with:

```sh
go install github.com/jstewart/jstlogger@latest
```

A binary installed that way reports its version as `dev`.
