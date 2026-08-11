package go_codegen

import (
	"log"

	"github.com/labset/protobuf-toolchain/pkg/codegen"
	"google.golang.org/protobuf/compiler/protogen"
)

type echoGenerator struct {
	params map[string]string
}

func (g *echoGenerator) Generate(plugin *protogen.Plugin) error {
	for _, file := range plugin.Files {
		if !file.Generate {
			continue
		}
		log.Printf("echo: processed %s", file.Desc.Path())
	}
	return nil
}

func newEchoGenerator(params map[string]string) codegen.Generator {
	return &echoGenerator{params: params}
}
