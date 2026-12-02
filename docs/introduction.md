---
title: Introduction
weight: 1
---

This package provides an easy way to generate a feed for your Laravel Go application. Supported formats are RSS, Atom and JSON Feed. Configure a feed and a function that returns the items that should appear in it.

Your application chooses the models, queries, ordering and rendered HTML. The package handles serialization, URL resolution, timestamps and content types. You can render a feed to bytes without starting an application, or register named Laravel routes with fresh loaders.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md). See [customization](customization.md) for application models, views and renderer replacement, and [HTTP integration](http.md) for route behavior.
