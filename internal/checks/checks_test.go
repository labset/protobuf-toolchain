package checks

import (
	"context"
	"testing"

	"buf.build/go/bufplugin/check"
	"buf.build/go/bufplugin/check/checktest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// protosDir is the real labset protos, resolved so fixtures can import
// labset/plugin/v1/options.proto and labset/data/v1/entity.proto.
const protosDir = "../../protos"

func TestSpec(t *testing.T) {
	checktest.SpecTest(t, Spec)
}

// runCheck compiles the fixture at caseDir/filePath and returns the annotations
// produced by ruleID alone.
func runCheck(t *testing.T, ruleID string, caseDir string, filePath string) []check.Annotation {
	t.Helper()
	ctx := context.Background()
	request, err := (&checktest.RequestSpec{
		Files: &checktest.ProtoFileSpec{
			DirPaths:  []string{caseDir, protosDir},
			FilePaths: []string{filePath},
		},
		RuleIDs: []string{ruleID},
	}).ToRequest(ctx)
	require.NoError(t, err)

	client, err := check.NewClientForSpec(Spec)
	require.NoError(t, err)
	response, err := client.Check(ctx, request)
	require.NoError(t, err)
	return response.Annotations()
}

// assertMessages asserts the annotations carry ruleID and, in order, contain each
// wantContains substring.
func assertMessages(
	t *testing.T,
	ruleID string,
	annotations []check.Annotation,
	wantContains []string,
) {
	t.Helper()
	require.Len(t, annotations, len(wantContains))
	for i, annotation := range annotations {
		assert.Equal(t, ruleID, annotation.RuleID())
		assert.Contains(t, annotation.Message(), wantContains[i])
	}
}
