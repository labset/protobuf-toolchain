package go_codegen

import (
	"fmt"
	"strings"

	"github.com/labset/protobuf-toolchain/pkg/codegen"
)

func GeneratorForMode(raw string) (codegen.Generator, error) {
	p := parseParams(raw)
	switch p.mode {
	case "echo":
		return newEchoGenerator(p.rest), nil
	default:
		return nil, fmt.Errorf("unknown generator mode %q", p.mode)
	}
}

type params struct {
	mode string
	rest map[string]string
}

func parseParams(raw string) params {
	p := params{rest: map[string]string{}}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		key, value, _ := strings.Cut(part, "=")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "mode" {
			p.mode = value
			continue
		}
		p.rest[key] = value
	}
	return p
}
