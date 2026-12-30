package sourcechecks

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// packageStateAllowlistFileName lists the variables that still hold state.
const packageStateAllowlistFileName = "scripts-check/package-level-variables-allowed.txt"

// TestIntegrationPackageState checks that the core, the runtime and the
// libraries get no new package variable with state, which belongs in the
// state struct of a run, see docs/RunState.md.
func TestIntegrationPackageState(t *testing.T) {
	t.Chdir(repositoryRoot)
	variables, err := StateVariablesFind(".")
	if err != nil {
		t.Fatal(err)
	}
	allowlist, err := os.ReadFile(packageStateAllowlistFileName)
	if err != nil {
		t.Fatal(err)
	}
	allowed := strings.Fields(string(allowlist))
	for _, variable := range variables {
		if !slices.Contains(allowed, variable) {
			t.Errorf("package variable with state, put it in the state struct of a run, see docs/RunState.md: %s", variable)
		}
	}
	for _, variable := range allowed {
		if !slices.Contains(variables, variable) {
			t.Errorf("removed or no longer state, take it out of %s: %s", packageStateAllowlistFileName, variable)
		}
	}
}
