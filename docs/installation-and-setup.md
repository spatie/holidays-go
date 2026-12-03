---
title: Installation and setup
weight: 2
---

You can install the package using Go modules:

```sh
go get github.com/spatie/holidays-go@v0.1.2
```

This package requires Go 1.27 or newer.

There are no external Go modules or runtime dependencies on PHP, ICU or a web service. CGO is not required. Linux, macOS and Windows are tested in CI.

Korean holidays use Korean lunar data generated from ICU 76.1. You do not need to install ICU yourself.

Import the package as `github.com/spatie/holidays-go` and call it `holidays` in Go code.
