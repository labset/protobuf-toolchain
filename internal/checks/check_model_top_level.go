package checks

import (
	"context"

	"buf.build/go/bufplugin/check"
	"buf.build/go/bufplugin/check/checkutil"
	"buf.build/go/bufplugin/descriptor"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var modelTopLevelRuleSpec = &check.RuleSpec{
	ID:      "MODEL_TOP_LEVEL",
	Default: true,
	Purpose: "Checks that the labset.plugin.v1.message option is only applied to top-level messages.",
	Type:    check.RuleTypeLint,
	Handler: checkutil.NewFileRuleHandler(checkModelTopLevel, checkutil.WithoutImports()),
}

func checkModelTopLevel(
	_ context.Context,
	responseWriter check.ResponseWriter,
	_ check.Request,
	fileDescriptor descriptor.FileDescriptor,
) error {
	forEachTopLevelMessage(
		fileDescriptor.ProtoreflectFileDescriptor(),
		func(messageDescriptor protoreflect.MessageDescriptor) {
			flagNestedModels(responseWriter, messageDescriptor)
		},
	)
	return nil
}

// flagNestedModels walks the nested messages of parent and annotates any that carry
// the labset.plugin.v1.message option.
func flagNestedModels(responseWriter check.ResponseWriter, parent protoreflect.MessageDescriptor) {
	nested := parent.Messages()
	for i := 0; i < nested.Len(); i++ {
		messageDescriptor := nested.Get(i)
		if isModel(messageDescriptor) {
			responseWriter.AddAnnotation(
				check.WithDescriptor(messageDescriptor),
				check.WithMessagef(
					"Nested message %q must not carry the labset.plugin.v1.message option; only top-level messages may.",
					messageDescriptor.Name(),
				),
			)
		}
		flagNestedModels(responseWriter, messageDescriptor)
	}
}
