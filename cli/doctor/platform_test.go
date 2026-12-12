package doctor

import (
	"slices"
	"testing"

	"github.com/whisk-run/contract"
)

func TestInjectedNamesComeFromTheVariableColumn(t *testing.T) {
	names := injectedNames(contract.EnvironmentDoc)
	for _, want := range []string{"PORT", "OTEL_LOGS_EXPORTER", "DATABASE_URL", "WHISK_STORAGE_REGION"} {
		if !slices.Contains(names, want) {
			t.Errorf("%s is injected but not named", want)
		}
	}
	for _, never := range []string{"APP_OUT_OF_MEMORY", "APP_MEMORY_HIGH"} {
		if slices.Contains(names, never) {
			t.Errorf("%s is an error code in the value column, not a variable", never)
		}
	}
}
