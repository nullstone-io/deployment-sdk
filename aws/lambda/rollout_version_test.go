package lambda

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVersionsToKeep(t *testing.T) {
	intPtr := func(i int) *int { return &i }

	tests := []struct {
		name             string
		output           *int
		wantKeep         int
		wantUsingDefault bool
	}{
		{name: "output missing uses default", output: nil, wantKeep: DefaultVersionsToKeep, wantUsingDefault: true},
		{name: "output set", output: intPtr(5), wantKeep: 5},
		{name: "output matching default is not reported as default", output: intPtr(DefaultVersionsToKeep), wantKeep: DefaultVersionsToKeep},
		{name: "zero keeps the live version", output: intPtr(0), wantKeep: 1},
		{name: "negative keeps the live version", output: intPtr(-2), wantKeep: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			keep, usingDefault := VersionsToKeep(test.output)
			assert.Equal(t, test.wantKeep, keep)
			assert.Equal(t, test.wantUsingDefault, usingDefault)
		})
	}
}

func TestPrintRolloutOutputs(t *testing.T) {
	intPtr := func(i int) *int { return &i }

	tests := []struct {
		name           string
		alias          string
		versionsToKeep *int
		want           string
	}{
		{name: "no alias prints nothing", alias: "", versionsToKeep: intPtr(5), want: ""},
		{
			name:  "alias without versions to keep reports the default",
			alias: "live",
			want:  "\tlambda_alias:   live\n\tlambda_versions_to_keep: 3 (using default)\n",
		},
		{
			name:           "alias with versions to keep",
			alias:          "live",
			versionsToKeep: intPtr(5),
			want:           "\tlambda_alias:   live\n\tlambda_versions_to_keep: 5\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			PrintRolloutOutputs(buf, test.alias, test.versionsToKeep)
			assert.Equal(t, test.want, buf.String())
		})
	}
}
