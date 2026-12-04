// Package main is the nostos CLI entrypoint at the module root, so
// `go install github.com/yurifrl/nostos@latest` works.
package main

import "github.com/yurifrl/nostos/internal/cli"

func main() { cli.Main() }
