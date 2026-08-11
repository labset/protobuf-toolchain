package main

import (
	gocodegen "github.com/labset/protobuf-toolchain/internal/go-codegen"
	"google.golang.org/protobuf/compiler/protogen"
)

func main() {
	protogen.Options{}.Run(func(plugin *protogen.Plugin) error {
		generator, err := gocodegen.GeneratorForMode(plugin.Request.GetParameter())
		if err != nil {
			return err
		}

		return generator.Generate(plugin)
	})
}
