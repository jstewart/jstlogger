---
title: Download a release
weight: 1
---

Prebuilt binaries are available for macOS, Linux and Windows, on both
Intel/AMD (`amd64`) and ARM (`arm64`) machines.

{{% steps %}}

### Download

Go to the [releases page](https://github.com/jstewart/jstlogger/releases)
and download the archive for your system: a `.tar.gz` for macOS and Linux,
or a `.zip` for Windows.

### Unpack it and put it on your PATH

```sh
tar -xzf jstlogger_0.1.0_darwin_arm64.tar.gz
mv jstlogger ~/.local/bin/    # or any directory on your PATH
```

### Check that it runs

```sh
jstlogger --version
```

{{% /steps %}}

{{< callout type="warning" >}}
**macOS:** the binaries aren't signed, so the first time you run jstlogger,
macOS says it "cannot be opened because the developer cannot be verified".
To allow it, either run `xattr -d com.apple.quarantine jstlogger`, or
right-click the file in Finder, choose **Open** and confirm. You only need
to do this once.
{{< /callout >}}

## Verifying the download

Each release includes a `checksums.txt`. To check your download against it,
run this in the folder you downloaded to:

```sh
shasum -a 256 -c checksums.txt --ignore-missing   # macOS
sha256sum -c --ignore-missing checksums.txt       # Linux
```

## Installing with Go

If you have Go installed, you can build and install the latest release in
one step:

```sh
go install github.com/jstewart/jstlogger@latest
```

A copy installed this way shows its version as `dev`.

## Next

Run `jstlogger` once to create your
[config file]({{< relref "/docs/getting-started/config-file.md" >}}).
