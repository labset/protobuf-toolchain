package main

import (
	"buf.build/go/bufplugin/check"

	"github.com/labset/protobuf-toolchain/internal/checks"
)

func main() {
	check.Main(checks.Spec)
}
