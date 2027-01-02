//go:build integration

package ledger

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/testsupport/fixture/e2e"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type ledgerReferenceBatchRunner struct {
	db.TxRunner
	failAt     int
	batches    []int
	gets       int
	unexpected []string
}

func (r *ledgerReferenceBatchRunner) InTenantTx(ctx context.Context, tenantID uuid.UUID, fn func(context.Context, db.Tx) error) error {
	return r.TxRunner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		return fn(ctx, ledgerReferenceBatchTx{Tx: tx, runner: r})
	})
}

type ledgerReferenceBatchTx struct {
	db.Tx
	runner *ledgerReferenceBatchRunner
}

func (tx ledgerReferenceBatchTx) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	lowerSQL := strings.ToLower(sql)
	if strings.Contains(sql, "GetOperationReferences") {
		tx.runner.gets++
		ids, ok := args[1].([]uuid.UUID)
		if !ok {
			return nil, fmt.Errorf("operation reference ids have type %T", args[1])
		}
		tx.runner.batches = append(tx.runner.batches, len(ids))
		if tx.runner.failAt == len(tx.runner.batches) {
			return nil, db.ErrUnavailable
		}
	} else if strings.Contains(lowerSQL, "app.operations") {
		tx.runner.unexpected = append(tx.runner.unexpected, sql)
		return nil, fmt.Errorf("unexpected individual operation lookup during ledger history: %s", sql)
	}
	return tx.Tx.Query(ctx, sql, args...)
}

func (tx ledgerReferenceBatchTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if strings.Contains(strings.ToLower(sql), "app.operations") {
		tx.runner.unexpected = append(tx.runner.unexpected, sql)
	}
	return tx.Tx.QueryRow(ctx, sql, args...)
}

func (tx ledgerReferenceBatchTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if strings.Contains(strings.ToLower(sql), "app.operations") {
		tx.runner.unexpected = append(tx.runner.unexpected, sql)
	}
	return tx.Tx.Exec(ctx, sql, args...)
}

func seedLedgerHistoryRows(t *testing.T, f *e2e.Scenario, tenantID, actorID, partyID uuid.UUID, count int) {
	t.Helper()
	ctx := context.Background()
	if err := f.Runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		// Loading the fixture is not what is measured, and with every package running at once
		// it can take longer than the statement timeout of the application role.
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = '60s'`); err != nil {
			return err
		}
		var ledgerID uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO app.party_ledgers (tenant_id, party_id, role, currency)
			VALUES ($1, $2, 'customer', 'ARS') RETURNING id`, tenantID, partyID).Scan(&ledgerID); err != nil {
			return err
		}
		date := f.Clock.Now().UTC().Format("2006-01-02")
		_, err := tx.Exec(ctx, `WITH created_operations AS (
			INSERT INTO app.operations (tenant_id, owner, kind, effective_on, actor_user_id)
			SELECT $1, 'ledger', 'customer_receipt', $3::date, $4 FROM generate_series(1, $5)
			RETURNING id
		)
		INSERT INTO app.ledger_entries (tenant_id, ledger_id, operation_id, line_number, kind, source_id,
			signed_amount_cents, currency, effective_on, description)
		SELECT $1, $2, id, 1, 'customer_receipt', id, 1, 'ARS', $3::date, 'batch fixture'
		FROM created_operations`, tenantID, ledgerID, date, actorID, count)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func newHistoryCustomer(t *testing.T, f *e2e.Scenario, actor authz.Principal, name string) uuid.UUID {
	t.Helper()
	created, err := f.Parties.Create(context.Background(), actor, party.NewParty{Name: name, Email: receiptEmail(), Roles: []party.Role{party.RoleCustomer}}, party.RequestMeta{})
	if err != nil {
		t.Fatal(err)
	}
	return created.ID
}

// T-007-B103 (R12): history resolves exactly 1,000 and 20,000 distinct operations in bounded
// 1,000-id queries; a failed second batch returns 503 without writing a partial page.
func TestLedgerHistoryReferenceBatchBoundariesAndFailure(t *testing.T) {
	f := newReceiptScenario(t)
	admin := f.A.Users["admin"].Principal
	for _, tc := range []struct {
		count int
		want  int
	}{{1000, 1}, {20000, 20}} {
		t.Run(fmt.Sprintf("entries_%d", tc.count), func(t *testing.T) {
			partyID := newHistoryCustomer(t, f, admin, fmt.Sprintf("History batch %d", tc.count))
			seedLedgerHistoryRows(t, f, admin.TenantID, admin.UserID, partyID, tc.count)
			runner := &ledgerReferenceBatchRunner{TxRunner: f.Runner}
			service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
			page, err := service.Entries(context.Background(), admin.TenantID, partyID, party.RoleCustomer, EntryFilter{Currency: "ARS", Limit: 1})
			if err != nil || len(page.Items) != 1 || page.CurrentBalance.AmountCents != int64(tc.count) {
				t.Fatalf("history page items=%d balance=%d err=%v", len(page.Items), page.CurrentBalance.AmountCents, err)
			}
			if len(runner.batches) != tc.want {
				t.Fatalf("reference query batches=%v, want %d batches", runner.batches, tc.want)
			}
			if runner.gets != tc.want {
				t.Fatalf("operation reference gets=%d, want exactly %d batched gets", runner.gets, tc.want)
			}
			if len(runner.unexpected) != 0 {
				t.Fatalf("individual operation lookup(s) found: %v", runner.unexpected)
			}
			for i, size := range runner.batches {
				if size != 1000 {
					t.Fatalf("reference batch %d has %d ids, want exactly 1000: %v", i+1, size, runner.batches)
				}
			}
		})
	}

	partyID := newHistoryCustomer(t, f, admin, "History batch failure")
	seedLedgerHistoryRows(t, f, admin.TenantID, admin.UserID, partyID, 1001)
	runner := &ledgerReferenceBatchRunner{TxRunner: f.Runner, failAt: 2}
	service := NewService(runner, audit.NewRecorder(), f.Parties, f.Companies, f.Users, f.Clock)
	router := chi.NewRouter()
	RegisterRoutes(router, service, nil)
	req := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/parties/%s/ledgers/customer/entries?currency=ARS", partyID), nil)
	req = req.WithContext(authz.WithPrincipal(req.Context(), admin))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 503 || strings.Contains(rec.Body.String(), `"items"`) || strings.Contains(rec.Body.String(), "batch fixture") {
		t.Fatalf("partial history response status=%d body=%s, want a clean 503 problem", rec.Code, rec.Body.String())
	}
	if len(runner.batches) != 2 || runner.batches[0] != 1000 || runner.batches[1] != 1 {
		t.Fatalf("failed reference query batches=%v, want [1000 1]", runner.batches)
	}
	if runner.gets != 2 {
		t.Fatalf("operation reference gets=%d, want exactly 2 batched gets", runner.gets)
	}
	if len(runner.unexpected) != 0 {
		t.Fatalf("individual operation lookup(s) found: %v", runner.unexpected)
	}
}
