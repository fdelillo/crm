package quote

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// requestKey is the unique key of the request id of a receipt: when it is the one that fails, the id was taken at the same time
// by a command of another project.
const requestKey = "quote_commands_tenant_request_key"

// errCounterMissing is a counter that is not there when the command runs although EnsureQuoteCounter ran before it: a broken
// invariant of the design, never something the command repairs by creating it (005/DD-5, INV-18).
var errCounterMissing = errors.New("quote: the company has no quote counter")

func isNotFound(err error) bool { return errors.Is(db.MapError(err), db.ErrNotFound) }

// projectError translates what projects answers: a project that is not the company's is the 404 of the quotes.
func projectError(err error) error {
	if errors.Is(err, project.ErrNotFound) {
		return ErrNotFound
	}
	return err
}

// Create adds an empty draft to a project with the next number of the company, the receipt of its request and its audit, in one
// transaction (005/plan §4.2):
//
//  1. a short read checks that the project is the company's (ErrNotFound before the content is judged), then recognizes a
//     request that was already confirmed and answers it again, before the defaults and before any new precondition, even if
//     the project was archived since; another actor or another content is ErrRequestConflict;
//  2. a company with no counter gets it from EnsureQuoteCounter, in a transaction of its own with no business effect;
//  3. the transaction of the command reads the defaults of 002 with no lock, locks the counter (FOR NO KEY UPDATE, not a write),
//     locks the project, looks at the request again under that lock and only then checks the project and writes: nothing is
//     written before the project is locked, so a reconciliation can wait for it (INV-18);
//  4. if the COMMIT itself fails, nothing is assumed: see reconcile.
//
// T-005-B102 (005/US-1.1, US-1.9, FR-001, FR-010, FR-013, BR-01, BR-04, DD-2, DD-5, INV-2, INV-18)
func (s *Service) Create(ctx context.Context, p authz.Principal, in NewQuote, meta RequestMeta) (Result, error) {
	if !canManage(p) {
		return Result{}, authz.ErrForbidden
	}
	norm, fields := normalizeNewQuote(in)
	fp := createFingerprint(p, norm)
	var out Result
	replayed, hasCounter := false, false
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		// The project has to be the company's before the content is judged: another company's project is the same 404 whatever
		// the body says, and nothing is written for it, not even a counter (005/plan §8.1).
		project, err := s.d.Projects.CommercialProjectInTx(ctx, tx, p, in.ProjectID)
		if err != nil {
			return projectError(err)
		}
		q := store.New(tx)
		if fields != nil {
			return s.invalidRequest(ctx, q, p, in.RequestID, fields)
		}
		res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp)
		if err != nil || found {
			out, replayed = res, found
			return err
		}
		// An archived project is refused before anything is written, not even the counter of the company; the command checks it
		// again under the lock of the project (005/plan §4.5, PA-1).
		if project.Archived {
			return ErrInvalidState
		}
		hasCounter, err = q.QuoteCounterExists(ctx, p.TenantID)
		if err != nil {
			return fmt.Errorf("quote: look for the counter: %w", db.MapError(err))
		}
		return nil
	})
	if err != nil {
		return Result{}, err
	}
	if replayed {
		return out, nil
	}
	if !hasCounter {
		if err := s.ensureCounter(ctx, p.TenantID); err != nil {
			return Result{}, err
		}
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Result{}, fmt.Errorf("quote: new quote id: %w", err)
	}
	completed := false
	err = s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		defaults, err := s.d.Defaults.QuoteDefaultsInTx(ctx, tx, p.TenantID)
		if err != nil {
			return fmt.Errorf("quote: quote defaults: %w", err)
		}
		counter, err := q.LockQuoteCounter(ctx, p.TenantID)
		if err != nil {
			if isNotFound(err) {
				return errCounterMissing
			}
			return fmt.Errorf("quote: lock counter: %w", db.MapError(err))
		}
		ref, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, norm.ProjectID)
		if err != nil {
			return projectError(err)
		}
		// The same request may have committed while this one waited for the locks.
		if res, found, err := s.replay(ctx, tx, p, norm.RequestID, fp); err != nil || found {
			out = res
			return err
		}
		if ref.Archived {
			return ErrInvalidState // a project with origin ongoing may have quotes; an archived one may not (005/PA-1, plan §4.5)
		}
		if counter.LastNumber >= maxSafeInteger {
			return ErrInvalidState
		}
		now := storedInstant(s.d.Clock.Now())
		number := counter.LastNumber + 1
		if err := q.AdvanceQuoteCounter(ctx, store.AdvanceQuoteCounterParams{TenantID: p.TenantID, LastNumber: number, Now: now}); err != nil {
			return fmt.Errorf("quote: advance counter: %w", db.MapError(err))
		}
		row, err := q.InsertQuote(ctx, store.InsertQuoteParams{ID: id, TenantID: p.TenantID, ProjectID: ref.ID, Number: number, Title: norm.Title,
			Currency: ref.Currency, ValidityDays: int32(defaults.ValidityDays), Terms: textColumn(defaults.Terms), ActorUserID: p.UserID, Now: now})
		if err != nil {
			return fmt.Errorf("quote: insert quote: %w", db.MapError(err))
		}
		cmd, err := q.InsertQuoteCommand(ctx, store.InsertQuoteCommandParams{TenantID: p.TenantID, RequestID: norm.RequestID, ActorUserID: p.UserID,
			CommandKind: string(CommandCreate), QuoteID: row.ID, ProjectID: ref.ID, FingerprintVersion: fingerprintVersion, Fingerprint: fp,
			ResultQuoteRevision: row.Revision, ResultProjectRevision: ref.Revision, ResultStatus: string(StatusDraft), ResultWarningCode: pgtype.Text{}, Now: now})
		if err != nil {
			var taken *db.ConstraintError
			if errors.As(db.MapError(err), &taken) && taken.Constraint == requestKey {
				return ErrRequestConflict // the id was taken at the same time by a command of another project
			}
			return fmt.Errorf("quote: insert receipt: %w", db.MapError(err))
		}
		// The audit names the quote, its project, the request and the revision: never the title, a price or a text (data-model §7).
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "quote.created", TargetType: "quote",
			TargetID: &row.ID, Data: map[string]any{"command_id": norm.RequestID.String(), "project_id": ref.ID.String(), "revision": row.Revision},
			IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("quote: audit created: %w", err)
		}
		out = Result{Quote: s.quoteOf(p, row, nil, nil, false), Receipt: receiptOf(cmd), Warnings: warningsOf(cmd)}
		completed = true
		return nil
	})
	switch {
	case err == nil:
		return out, nil
	case !completed:
		// The function failed (or never ran): the rollback is certain.
		return Result{}, err
	default:
		return s.reconcile(ctx, p, norm.ProjectID, norm.RequestID, fp, err)
	}
}

// ensureCounter creates the counter of a company created after migration 00017, in a short transaction of its own, before the
// command that needs it: idempotent, with no audit and no business effect, so repeating it after a lost answer is harmless. The
// command only locks the row and never creates it (005/DD-5, INV-18).
// T-005-B102 (005/DD-2, DD-5, INV-18)
func (s *Service) ensureCounter(ctx context.Context, tenantID uuid.UUID) error {
	return s.d.Runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		if err := store.New(tx).EnsureQuoteCounter(ctx, tenantID); err != nil {
			return fmt.Errorf("quote: ensure counter: %w", db.MapError(err))
		}
		return nil
	})
}

// replay looks up the receipt of a request. A receipt of another actor or another fingerprint (which covers another kind of
// command, project or content) is ErrRequestConflict and says nothing of the other command. A matching one is answered with
// its receipt and warnings and the quote as it is now: the receipt never repeats an effect (005/DD-2).
func (s *Service) replay(ctx context.Context, tx db.Tx, p authz.Principal, requestID uuid.UUID, fp []byte) (Result, bool, error) {
	q := store.New(tx)
	cmd, err := q.FindQuoteCommand(ctx, store.FindQuoteCommandParams{TenantID: p.TenantID, RequestID: requestID})
	if err != nil {
		if isNotFound(err) {
			return Result{}, false, nil
		}
		return Result{}, false, fmt.Errorf("quote: find request: %w", db.MapError(err))
	}
	if cmd.ActorUserID != p.UserID || cmd.FingerprintVersion != fingerprintVersion || !bytes.Equal(cmd.Fingerprint, fp) {
		return Result{}, false, ErrRequestConflict
	}
	row, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: cmd.QuoteID})
	if err != nil {
		return Result{}, false, fmt.Errorf("quote: quote of the receipt: %w", db.MapError(err))
	}
	current, err := s.readQuote(ctx, tx, p, row)
	if err != nil {
		return Result{}, false, err
	}
	return Result{Quote: current, Receipt: receiptOf(cmd), Warnings: warningsOf(cmd)}, true, nil
}

// Get returns a quote of the company, whatever its status and whether its project is archived or not. One that does not exist
// or is another company's is ErrNotFound. Reading changes nothing: no revision, no audit (005/INV-17).
// T-005-B102 (005/US-1.7, FR-001, FR-017, DD-5)
func (s *Service) Get(ctx context.Context, p authz.Principal, id uuid.UUID) (Quote, error) {
	if !canManage(p) {
		return Quote{}, authz.ErrForbidden
	}
	var out Quote
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		row, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		out, err = s.readQuote(ctx, tx, p, row)
		return err
	})
	if err != nil {
		return Quote{}, err
	}
	return out, nil
}

// List returns a page of the quotes of a project, archived or not, newest number first. A project that is not the company's is
// ErrNotFound, never an empty page (005/DD-5).
// T-005-B102 (005/US-1.7, FR-001, DD-5)
func (s *Service) List(ctx context.Context, p authz.Principal, projectID uuid.UUID, f ListFilter) (Page, error) {
	if !canManage(p) {
		return Page{}, authz.ErrForbidden
	}
	if f.Limit <= 0 {
		f.Limit = defaultListLimit
	}
	var page Page
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.d.Projects.CommercialProjectInTx(ctx, tx, p, projectID); err != nil {
			return projectError(err)
		}
		args := store.ListQuotesParams{TenantID: p.TenantID, ProjectID: projectID, RowLimit: int32(f.Limit + 1), RowOffset: int32(f.Offset)}
		if f.Status != nil {
			args.HasStatus, args.Status = true, string(*f.Status)
		}
		q := store.New(tx)
		rows, err := q.ListQuotes(ctx, args)
		if err != nil {
			return fmt.Errorf("quote: list quotes: %w", db.MapError(err))
		}
		if len(rows) > f.Limit {
			page.HasMore, rows = true, rows[:f.Limit]
		}
		page.Items, err = s.readQuotes(ctx, tx, p, rows)
		return err
	})
	if err != nil {
		return Page{}, err
	}
	return page, nil
}

// RejectInvalidCreate answers a creation whose body is not a valid command: ErrNotFound unless the project belongs to the company
// of the caller (the 404 of another company's project comes first, like the routes of 004, 005/plan §8.1), then
// ErrRequestConflict if requestID (uuid.Nil when the body has none that can be read) already has its receipt, and otherwise
// fields. Nothing is written.
// T-005-B102 (005/DD-2, plan §8.1)
func (s *Service) RejectInvalidCreate(ctx context.Context, p authz.Principal, projectID, requestID uuid.UUID, fields FieldErrors) error {
	if !canManage(p) {
		return authz.ErrForbidden
	}
	return s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.d.Projects.CommercialProjectInTx(ctx, tx, p, projectID); err != nil {
			return projectError(err)
		}
		return s.invalidRequest(ctx, store.New(tx), p, requestID, fields)
	})
}

// invalidRequest decides between the fields and the conflict for a body that is not valid, for every command with a receipt. A
// request id that already has its receipt is a request that already happened, whatever this body says: its answer is the 409 of
// the conflict, never a 422 that would invite the client to fix the body and send the same request again (Codex review of PR 155).
func (s *Service) invalidRequest(ctx context.Context, q *store.Queries, p authz.Principal, requestID uuid.UUID, fields FieldErrors) error {
	if requestID == uuid.Nil {
		return fields
	}
	if _, err := q.FindQuoteCommand(ctx, store.FindQuoteCommandParams{TenantID: p.TenantID, RequestID: requestID}); err != nil {
		if isNotFound(err) {
			return fields
		}
		return fmt.Errorf("quote: find request: %w", db.MapError(err))
	}
	return ErrRequestConflict
}
