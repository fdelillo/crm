package app

import (
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote"
	"github.com/fdelillo/crm/internal/tenant"
	"log/slog"
)

// PeriodicTasks registers system work with the dispatcher, keeping each query with its owner. The cleanup sweep of retired attachments
// (ADR-037) takes the same project service as the API, so it deletes through the same measured object store, and the directory of
// companies. Both are required: a sweep that is left out without a word is how a retired file stays in the bucket with no deadline. So is
// the quote service, whose check says when an open public link was signed with a key this process does not have.
// T-004-B610 (ADR-037 §1), T-005-B602 (005/plan §12.3 D-3)
func PeriodicTasks(runner db.TxRunner, c clock.Clock, logger *slog.Logger, projects *project.Service, quotes *quote.Service, companies project.CompanyDirectory) []outbox.PeriodicTask {
	if projects == nil || quotes == nil || companies == nil {
		panic("app: the periodic tasks need the project service, the quote service and the directory of companies")
	}
	return []outbox.PeriodicTask{identity.NewCleanup(runner, logger), outbox.NewStats(runner, c), tenant.NewRoleInventory(runner),
		projects.AttachmentCleanupSweep(companies), quotes.LinkKeyCheck(companies)}
}
