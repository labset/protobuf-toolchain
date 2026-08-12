package checks

import "testing"

func TestModelTopLevelCheck(t *testing.T) {
	const ruleID = "MODEL_TOP_LEVEL"
	tests := map[string]struct {
		caseDir      string
		wantContains []string
	}{
		"top-level model with plain nested message": {
			caseDir: "golden/model_top_level/valid",
		},
		"nested model": {
			caseDir:      "golden/model_top_level/nested",
			wantContains: []string{`Nested message "Variant" must not carry`},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			annotations := runCheck(t, ruleID, tt.caseDir, "labset/store/v1/models.proto")
			assertMessages(t, ruleID, annotations, tt.wantContains)
		})
	}
}
