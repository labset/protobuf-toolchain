package checks

import (
	"buf.build/go/bufplugin/check"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	pluginV1 "github.com/labset/protobuf-toolchain/api/labset/plugin/v1"
)

// Spec is the labset lint plugin spec, exposing the checks that govern ROLE_ENTITY
// models declared with the labset.plugin.v1.message option.
var Spec = &check.Spec{
	Rules: []*check.RuleSpec{
		modelFileStructureRuleSpec,
		modelTopLevelRuleSpec,
		modelEntityFieldRuleSpec,
	},
}

// entityFullName is the message a ROLE_ENTITY model embeds at field 1.
const entityFullName = "labset.data.v1.Entity"

// isModel reports whether the message carries the labset.plugin.v1.message option
// with role ROLE_ENTITY.
func isModel(messageDescriptor protoreflect.MessageDescriptor) bool {
	options := messageDescriptor.Options()
	if options == nil {
		return false
	}
	if !proto.HasExtension(options, pluginV1.E_Message) {
		return false
	}
	messageOptions, ok := proto.GetExtension(options, pluginV1.E_Message).(*pluginV1.MessageOptions)
	if !ok {
		return false
	}
	return messageOptions.GetRole() == pluginV1.Role_ROLE_ENTITY
}

// isNested reports whether the message is declared inside another message.
func isNested(messageDescriptor protoreflect.MessageDescriptor) bool {
	_, ok := messageDescriptor.Parent().(protoreflect.MessageDescriptor)
	return ok
}
