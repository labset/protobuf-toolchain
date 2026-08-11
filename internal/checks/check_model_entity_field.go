package checks

import (
	"context"

	"buf.build/go/bufplugin/check"
	"buf.build/go/bufplugin/check/checkutil"
	"buf.build/go/bufplugin/descriptor"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var modelEntityFieldRuleSpec = &check.RuleSpec{
	ID:      "MODEL_ENTITY_FIELD",
	Default: true,
	Purpose: "Checks that messages with the labset.plugin.v1.message option embed labset.data.v1.Entity at field 1.",
	Type:    check.RuleTypeLint,
	Handler: checkutil.NewFileRuleHandler(checkModelEntityField, checkutil.WithoutImports()),
}

func checkModelEntityField(
	_ context.Context,
	responseWriter check.ResponseWriter,
	_ check.Request,
	fileDescriptor descriptor.FileDescriptor,
) error {
	forEachTopLevelMessage(
		fileDescriptor.ProtoreflectFileDescriptor(),
		func(messageDescriptor protoreflect.MessageDescriptor) {
			if !isModel(messageDescriptor) {
				return
			}
			if reason := modelEntityFieldViolation(messageDescriptor); reason != "" {
				responseWriter.AddAnnotation(
					check.WithDescriptor(messageDescriptor),
					check.WithMessagef(
						"Message %q carries the labset.plugin.v1.message option but %s.",
						messageDescriptor.Name(), reason,
					),
				)
			}
		},
	)
	return nil
}

// modelEntityFieldViolation returns a reason if the message does not embed
// labset.data.v1.Entity at field number 1, or the empty string if it does.
func modelEntityFieldViolation(messageDescriptor protoreflect.MessageDescriptor) string {
	field := messageDescriptor.Fields().ByNumber(1)
	if field == nil {
		return "has no field at position 1"
	}
	message := field.Message()
	if message == nil || message.FullName() != entityFullName {
		return "does not embed " + entityFullName + " at field 1"
	}
	return ""
}
