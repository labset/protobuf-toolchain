package checks

import (
	"context"

	"buf.build/go/bufplugin/check"
	"buf.build/go/bufplugin/check/checkutil"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var modelTopLevelRuleSpec = &check.RuleSpec{
	ID:      "MODEL_TOP_LEVEL",
	Default: true,
	Purpose: "Checks that the labset.plugin.v1.message option is only applied to top-level messages.",
	Type:    check.RuleTypeLint,
	Handler: checkutil.NewMessageRuleHandler(checkModelTopLevel, checkutil.WithoutImports()),
}

// checkModelTopLevel detects the labset.plugin.v1.message option on nested messages.
func checkModelTopLevel(
	_ context.Context,
	responseWriter check.ResponseWriter,
	_ check.Request,
	messageDescriptor protoreflect.MessageDescriptor,
) error {
	if isModel(messageDescriptor) && isNested(messageDescriptor) {
		responseWriter.AddAnnotation(
			check.WithDescriptor(messageDescriptor),
			check.WithMessagef(
				"Nested message %q must not carry the labset.plugin.v1.message option; only top-level messages may.",
				messageDescriptor.Name(),
			),
		)
	}
	return nil
}
