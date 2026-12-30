package cx

import (
	"testing"
)

func TestFunctionalProgramGenerator(t *testing.T) {
	tests := []struct {
		scenario    string
		withLiteral bool
	}{
		{
			scenario:    "program without literal",
			withLiteral: false,
		},
		{
			scenario:    "program with literal",
			withLiteral: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.scenario, func(t *testing.T) {
			// OBJMODEL: state.CXProgramMng.CXProgramCreate(), phase 4 #371.
			// Now a constructor call, site S0049.
			sampleCxAstMake(t, tc.withLiteral)
		})
	}
}
