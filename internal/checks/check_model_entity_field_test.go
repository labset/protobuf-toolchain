package checks

import "testing"

func TestModelEntityFieldCheck(t *testing.T) {
	const ruleID = "MODEL_ENTITY_FIELD"
	tests := map[string]struct {
		caseDir      string
		wantContains []string
	}{
		"entity at field 1": {
			caseDir: "golden/model_entity_field/valid",
		},
		"role unspecified is not a model": {
			caseDir: "golden/model_entity_field/role_unspecified",
		},
		"missing entity": {
			caseDir:      "golden/model_entity_field/missing",
			wantContains: []string{"does not embed labset.data.v1.Entity at field 1"},
		},
		"entity at wrong position": {
			caseDir:      "golden/model_entity_field/wrong_position",
			wantContains: []string{"does not embed labset.data.v1.Entity at field 1"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			annotations := runCheck(t, ruleID, tt.caseDir, "labset/store/v1/models.proto")
			assertMessages(t, ruleID, annotations, tt.wantContains)
		})
	}
}
