package go_codegen

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseParams(t *testing.T) {
	tests := map[string]struct {
		raw      string
		wantMode string
		wantRest map[string]string
	}{
		"empty": {
			raw:      "",
			wantMode: "",
			wantRest: map[string]string{},
		},
		"mode only": {
			raw:      "mode=echo",
			wantMode: "echo",
			wantRest: map[string]string{},
		},
		"mode with rest": {
			raw:      "mode=go-sqlc-atlas,schema=app,migration=goose",
			wantMode: "go-sqlc-atlas",
			wantRest: map[string]string{"schema": "app", "migration": "goose"},
		},
		"rest before mode with spaces": {
			raw:      "schema=app, mode=echo",
			wantMode: "echo",
			wantRest: map[string]string{"schema": "app"},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := parseParams(tt.raw)
			assert.Equal(t, tt.wantMode, got.mode)
			assert.Equal(t, tt.wantRest, got.rest)
		})
	}
}

func TestGeneratorForMode(t *testing.T) {
	tests := map[string]struct {
		raw     string
		wantErr bool
	}{
		"echo mode":    {raw: "mode=echo", wantErr: false},
		"unknown mode": {raw: "mode=nope", wantErr: true},
		"no mode":      {raw: "", wantErr: true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			generator, err := GeneratorForMode(tt.raw)
			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, generator)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, generator)
		})
	}
}
