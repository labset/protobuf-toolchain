package checks

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModelFileStructureViolation(t *testing.T) {
	tests := map[string]struct {
		filePath   string
		pkg        string
		wantReason string
	}{
		"valid": {
			filePath:   "labset/store/v1/models.proto",
			pkg:        "labset.store.v1",
			wantReason: "",
		},
		"valid versioned suffix": {
			filePath:   "labset/store/v1beta1/models.proto",
			pkg:        "labset.store.v1beta1",
			wantReason: "",
		},
		"valid alpha suffix without digit": {
			filePath:   "labset/store/v1alpha/models.proto",
			pkg:        "labset.store.v1alpha",
			wantReason: "",
		},
		"non-identifier domain segment": {
			filePath:   "labset/store-x/v1/models.proto",
			pkg:        "labset.store-x.v1",
			wantReason: "is not under a <provider>/<domain>/<version> directory",
		},
		"wrong filename": {
			filePath:   "labset/store/v1/entities.proto",
			pkg:        "labset.store.v1",
			wantReason: "is not defined in a models.proto file",
		},
		"too few directories": {
			filePath:   "store/v1/models.proto",
			pkg:        "store.v1",
			wantReason: "is not under a <provider>/<domain>/<version> directory",
		},
		"invalid version directory": {
			filePath:   "labset/store/vone/models.proto",
			pkg:        "labset.store.vone",
			wantReason: "does not use a valid version directory such as v1",
		},
		"package mismatch": {
			filePath:   "labset/store/v1/models.proto",
			pkg:        "labset.other.v1",
			wantReason: "has package labset.other.v1 that does not match its directory path labset.store.v1",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tt.wantReason, modelFileStructureViolation(tt.filePath, tt.pkg))
		})
	}
}

func TestModelFileStructureCheck(t *testing.T) {
	const ruleID = "MODEL_FILE_STRUCTURE"
	tests := map[string]struct {
		caseDir      string
		filePath     string
		wantContains []string
	}{
		"valid": {
			caseDir:  "golden/model_file_structure/valid",
			filePath: "labset/store/v1/models.proto",
		},
		"wrong filename": {
			caseDir:      "golden/model_file_structure/wrong_filename",
			filePath:     "labset/store/v1/entities.proto",
			wantContains: []string{"is not defined in a models.proto file"},
		},
		"wrong package": {
			caseDir:      "golden/model_file_structure/wrong_package",
			filePath:     "labset/store/v1/models.proto",
			wantContains: []string{"does not match its directory path labset.store.v1"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			annotations := runCheck(t, ruleID, tt.caseDir, tt.filePath)
			assertMessages(t, ruleID, annotations, tt.wantContains)
		})
	}
}
