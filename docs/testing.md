---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` for additional correctness and idiomatic Go checks.

The tests parse generated XML and JSON, checking HTML round trips, escaping, offsets, attachment sizes, categories, author deduplication and entry order. Race-enabled tests also render the same input concurrently.

HTTP tests build isolated applications with `laraveltest.New`. They exercise named routes, GET and HEAD, fresh custom model loaders, environment prefixes, explicit overrides, native custom views, discovery markup and failure responses. There are no production services, database fixtures or external binaries to configure.
