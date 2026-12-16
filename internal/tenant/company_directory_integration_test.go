//go:build integration

package tenant_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/industrytemplate"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/outbox"
	"github.com/fdelillo/crm/internal/platform/password"
	"github.com/fdelillo/crm/internal/tenant"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// systemProbe reads, inside each crm_worker transaction, who it runs as and whether it is bound to a company.
type systemProbe struct {
	db.TxRunner
	mu   sync.Mutex
	seen []string // "user/role/tenant/bound"
}

func (r *systemProbe) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	if role != db.RoleWorker {
		return r.TxRunner.InSystemTx(ctx, role, fn)
	}
	return r.TxRunner.InSystemTx(ctx, role, func(ctx context.Context, tx db.Tx) error {
		var user, current string
		var company *string
		if err := tx.QueryRow(ctx, "SELECT current_user, current_setting('role'), app.current_tenant_id()::text").Scan(&user, &current, &company); err != nil {
			return err
		}
		_, bound := tx.TenantID()
		line := user + "/" + current
		if company != nil || bound {
			line += "/bound"
		}
		r.mu.Lock()
		r.seen = append(r.seen, line)
		r.mu.Unlock()
		return fn(ctx, tx)
	})
}

// T-004-B610 (case 1; ADR-037 §2, ADR-005): the list of companies is read as crm_worker with no company bound, comes back ordered by
// id, and is the same list the reprovision uses.
func TestCompanyIDsListsEveryCompanyAsWorker(t *testing.T) {
	runner := &systemProbe{TxRunner: db.NewTxRunner(pgtest.AppPool(t))}
	c := clock.Real{}
	ident := identity.NewService(runner, outbox.NewEnqueuer(c), c, 24*time.Hour, 7*24*time.Hour)
	svc := tenant.NewService(runner, ident, industrytemplate.NoopSeeder{}, password.NewHasher(2), audit.NewRecorder(), slog.New(slog.NewTextHandler(io.Discard, nil)))
	var created []uuid.UUID
	for range 3 {
		reg, err := svc.Register(context.Background(), tenant.Signup{Name: "Ana", Email: uuid.NewString() + "@example.com", Password: "a safe password 123",
			CompanyName: "Empresa", BaseCurrency: "ARS", IndustryTemplateCode: "generic"}, identity.RequestMeta{})
		if err != nil {
			t.Fatal(err)
		}
		created = append(created, reg.Tenant.ID)
	}
	runner.mu.Lock()
	runner.seen = nil
	runner.mu.Unlock()

	ids, err := svc.CompanyIDs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range created {
		if !slices.Contains(ids, id) {
			t.Errorf("the company %s is not in the list", id)
		}
	}
	// The database is shared with the other tests of the package, so the whole list is compared with the table itself: none
	// missing, none repeated, and in order.
	rows, err := pgtest.SuperuserPool(t).Query(context.Background(), "SELECT id FROM app.tenants")
	if err != nil {
		t.Fatal(err)
	}
	every, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(every, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	if !slices.Equal(ids, every) {
		t.Errorf("ids = %v, want every company once, ordered by id: %v", ids, every)
	}
	runner.mu.Lock()
	defer runner.mu.Unlock()
	if !slices.Equal(runner.seen, []string{"crm_worker/crm_worker"}) {
		t.Fatalf("transactions = %v, want one as crm_worker with no company", runner.seen)
	}
}
