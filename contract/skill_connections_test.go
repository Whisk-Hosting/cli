package contract

import (
	"regexp"
	"strings"
	"testing"

	"github.com/whisk-run/contract/connect"
)

func TestSkillNamesEveryTemplateFunction(t *testing.T) {
	full := FullSkill()
	for _, name := range append(connect.FunctionNames(), connect.ReferenceNames()...) {
		if !strings.Contains(full, "`"+name) {
			t.Errorf("the skill never names %s in backticks; list it with the connection references and functions in connections.md", name)
		}
	}
}

func TestSkillCitesNoPrivateDocument(t *testing.T) {
	private := regexp.MustCompile(`\b(ARCHITECTURE|BROKER|CADDY|CLI|COMMERCE-ENGINE|CONTENT-ENGINE|CONTRACT|CONTROL-PLANE|DASHBOARD|DEPLOYMENT|DESIGN|ENGINES|FORKS|HARNESS|INFRA|MANAGED-APPS|NODE-AGENT|SHOP-B2B)\.md\b`)
	if found := private.FindAllString(FullSkill(), -1); len(found) > 0 {
		t.Errorf("the skill cites %v, which agents cannot open; say what they need in the skill", found)
	}
}
