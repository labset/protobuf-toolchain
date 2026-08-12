package checks

import (
	"context"
	"path"
	"regexp"
	"strings"

	"buf.build/go/bufplugin/check"
	"buf.build/go/bufplugin/check/checkutil"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const modelsFileName = "models.proto"

// segmentRegexp matches a provider or domain directory segment.
var segmentRegexp = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// versionRegexp matches a package version segment such as v1, v1alpha or v1beta1.
var versionRegexp = regexp.MustCompile(`^v[0-9]+([a-z]+[0-9]*)?$`)

var modelFileStructureRuleSpec = &check.RuleSpec{
	ID:      "MODEL_FILE_STRUCTURE",
	Default: true,
	Purpose: "Checks that messages with the labset.plugin.v1.message option live in <provider>/<domain>/<version>/models.proto.",
	Type:    check.RuleTypeLint,
	Handler: checkutil.NewMessageRuleHandler(checkModelFileStructure, checkutil.WithoutImports()),
}

func checkModelFileStructure(
	_ context.Context,
	responseWriter check.ResponseWriter,
	_ check.Request,
	messageDescriptor protoreflect.MessageDescriptor,
) error {
	if !isModel(messageDescriptor) {
		return nil
	}
	protoFileDescriptor := messageDescriptor.ParentFile()
	filePath := protoFileDescriptor.Path()
	pkg := string(protoFileDescriptor.Package())
	if reason := modelFileStructureViolation(filePath, pkg); reason != "" {
		responseWriter.AddAnnotation(
			check.WithDescriptor(messageDescriptor),
			check.WithMessagef(
				"Message %q carries the labset.plugin.v1.message option but %s.",
				messageDescriptor.Name(), reason,
			),
		)
	}
	return nil
}

// modelFileStructureViolation detects a model not defined in
// <provider>/<domain>/<version>/models.proto with a matching package.
func modelFileStructureViolation(filePath string, pkg string) string {
	if path.Base(filePath) != modelsFileName {
		return "is not defined in a models.proto file"
	}
	dirs := strings.Split(path.Dir(filePath), "/")
	if len(dirs) != 3 || !segmentRegexp.MatchString(dirs[0]) ||
		!segmentRegexp.MatchString(dirs[1]) {
		return "is not under a <provider>/<domain>/<version> directory"
	}
	if !versionRegexp.MatchString(dirs[2]) {
		return "does not use a valid version directory such as v1"
	}
	if want := strings.Join(dirs, "."); pkg != want {
		return "has package " + pkg + " that does not match its directory path " + want
	}
	return ""
}
