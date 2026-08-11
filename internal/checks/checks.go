package checks

import (
	"buf.build/go/bufplugin/check"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	pluginV1 "github.com/labset/protobuf-toolchain/api/labset/plugin/v1"
)

// Spec is the labset lint plugin spec, exposing the checks that govern messages
// carrying the labset.plugin.v1.message option.
var Spec = &check.Spec{
	Rules: []*check.RuleSpec{
		modelFileStructureRuleSpec,
		modelTopLevelRuleSpec,
		modelEntityFieldRuleSpec,
	},
}

// entityFullName is the message a ROLE_ENTITY model embeds at field 1.
const entityFullName = "labset.data.v1.Entity"

// isModel reports whether the message carries the labset.plugin.v1.message option.
func isModel(messageDescriptor protoreflect.MessageDescriptor) bool {
	options := messageDescriptor.Options()
	if options == nil {
		return false
	}
	return proto.HasExtension(options, pluginV1.E_Message)
}

// forEachTopLevelMessage calls f for every top-level message in the file, skipping nested ones.
func forEachTopLevelMessage(
	fileDescriptor protoreflect.FileDescriptor,
	f func(protoreflect.MessageDescriptor),
) {
	messages := fileDescriptor.Messages()
	for i := 0; i < messages.Len(); i++ {
		f(messages.Get(i))
	}
}
