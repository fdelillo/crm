package quote

import (
	"context"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/project"
	"github.com/google/uuid"
)

// T-005-B107 (005/CL-12, CL-13, ADR-048): the provider declares quotes and nothing else, refuses a missing dependency, and
// refuses a change of currency that 004 would never send before it reads anything (a nil transaction proves it).
func TestProjectLinksRules(t *testing.T) {
	links := NewProjectLinks(audit.NewRecorder(), clock.Real{})
	if got := links.CoveredLinkSources(); len(got) != 1 || got[0] != project.LinkSourceQuotes {
		t.Fatalf("covered sources = %v, want quotes", got)
	}
	var _ project.CommercialLinks = links
	var _ project.LinkCoverage = links
	p := authz.Principal{TenantID: uuid.New(), UserID: uuid.New(), Role: authz.RoleAdmin}
	for _, in := range []project.CurrencyChangeInput{{FromCurrency: "ARS", ToCurrency: "ARS"}, {FromCurrency: "ARS", ToCurrency: "EUR"},
		{FromCurrency: "", ToCurrency: "USD"}} {
		if _, err := links.ChangeProjectCurrencyInTx(context.Background(), nil, p, uuid.New(), in); err == nil {
			t.Errorf("change %+v was accepted", in)
		}
	}
	for name, build := range map[string]func(){
		"audit": func() { NewProjectLinks(nil, clock.Real{}) },
		"clock": func() { NewProjectLinks(audit.NewRecorder(), nil) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("NewProjectLinks accepted a missing dependency")
				}
			}()
			build()
		})
	}
}
