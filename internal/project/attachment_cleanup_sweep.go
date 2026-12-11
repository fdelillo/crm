package project

import (
	"bytes"
	"context"
	"errors"
	"expvar"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project/store"
	"github.com/google/uuid"
)

// The values of the hourly cleanup of retired attachments (plan 004 §14, S-6). Changing one is an operational adjustment: this
// constant, that row, the runbook and the test that pins it.
const (
	attachmentCleanupSweepPeriod = time.Hour
	attachmentCleanupGrace       = 15 * time.Minute // a retirement younger than this may still be finishing its own Delete
	attachmentCleanupBatch       = 50               // rows per company and pass
	attachmentCleanupBudget      = 60 * time.Second // time for deleting per pass, by the injected clock
	attachmentCleanupMaxFailures = 3                // Delete failures in a row after which the pass stops deleting
)

// ErrAttachmentCleanupSweepIncomplete is what a pass returns when it could not measure every company. Its text is fixed on purpose:
// the dispatcher logs the error of a task as it is, so it never carries the text of the database or an id.
var ErrAttachmentCleanupSweepIncomplete = errors.New("project: attachment cleanup sweep incomplete")

// CompanyDirectory is what the sweep needs to know about the companies: their ids, in order. The consumer declares it and the
// tenant service satisfies it, so project imports neither tenant nor its store (ADR-001).
type CompanyDirectory interface {
	// CompanyIDs returns the id of every company, ordered by id. It sees nothing else of them.
	CompanyIDs(ctx context.Context) ([]uuid.UUID, error)
}

// The metrics of the sweep (plan §12.1). The gauges are sampled by the pass and read from memory, like the ones of the outbox: the
// scrape never queries the database. A pass that did not measure every company publishes -1, never a partial number, because a number
// that is too low would hide what the alert looks for. No key carries an id.
// T-004-B610 (ADR-037 §8)
var (
	attachmentCleanupSweepTotal = expvar.NewMap("attachment_cleanup_sweep_total") // cleaned, delete_failed, record_failed, company_failed
	publishedSweep              atomic.Pointer[AttachmentCleanupSweep]
)

func init() {
	for _, key := range []string{"cleaned", "delete_failed", "record_failed", "company_failed"} {
		attachmentCleanupSweepTotal.Add(key, 0)
	}
	expvar.Publish("attachment_cleanup_pending", expvar.Func(func() any {
		if sweep := publishedSweep.Load(); sweep != nil {
			if sample := sweep.sample.Load(); sample != nil {
				return sample.pending
			}
		}
		return int64(-1)
	}))
	// The age is computed when it is read, so it keeps growing between passes.
	expvar.Publish("attachment_cleanup_oldest_pending_seconds", expvar.Func(func() any {
		sweep := publishedSweep.Load()
		if sweep == nil {
			return float64(-1)
		}
		sample := sweep.sample.Load()
		switch {
		case sample == nil:
			return float64(-1)
		case sample.pending == 0:
			return float64(0)
		}
		return max(0, sweep.s.d.Clock.Now().Sub(sample.oldest).Seconds())
	}))
}

// backlogSample is what the last complete pass measured over every company: how many retired files still wait for their cleanup and
// the retirement of the oldest.
type backlogSample struct {
	pending int64
	oldest  time.Time
}

// AttachmentCleanupSweep is the hourly task that cleans the objects of retired attachments whose Delete never happened or failed
// (ADR-037). It visits each company with the role of that company, so it can do no more than the request that retires a file:
// read the retired rows of the company and record, once, that the object of one of them is gone.
type AttachmentCleanupSweep struct {
	s         *Service
	companies CompanyDirectory
	sample    atomic.Pointer[backlogSample]

	mu    sync.Mutex
	start *uuid.UUID // where the next pass starts; nil is the first company
}

// AttachmentCleanupSweep builds the task over the collaborators of the service (its transactions, its measured store, its clock and
// its logger) and publishes it as the source of the gauges. A directory of companies that is missing is a bug of the startup.
// T-004-B609 (ADR-037 §1, §2)
func (s *Service) AttachmentCleanupSweep(companies CompanyDirectory) *AttachmentCleanupSweep {
	if companies == nil {
		panic("project: attachment cleanup sweep without a directory of companies")
	}
	w := &AttachmentCleanupSweep{s: s, companies: companies}
	publishedSweep.Store(w)
	return w
}

// Name is the name the dispatcher logs the task with.
func (*AttachmentCleanupSweep) Name() string { return "attachment_cleanup_sweep" }

// Every is the period of the task: the dispatcher runs it at start and then once an hour.
func (*AttachmentCleanupSweep) Every() time.Duration { return attachmentCleanupSweepPeriod }

// stopReason says why a pass stopped deleting. The measuring never stops.
type stopReason string

const (
	stoppedNone   stopReason = "none"
	stoppedBudget stopReason = "budget"
	stoppedStore  stopReason = "store"
)

// sweepPass is the state of one pass.
type sweepPass struct {
	started       time.Time
	stopped       stopReason
	cut           *uuid.UUID // the company in which the deleting was cut
	deleteStreak  int        // Delete failures in a row, across companies
	cleaned       int
	failedRows    int
	failedCompany int
	pending       int64
	oldest        time.Time
	hasOldest     bool
}

// Run does one pass. It returns nil when every company was measured (a Delete that failed is not a failure of the pass), the error
// of the context when it was canceled, and ErrAttachmentCleanupSweepIncomplete when a company or the list of companies could not be
// read. No failure of a pass is final: the next one repeats the work.
// T-004-B609 (ADR-037 §4 to §7, §10, §11)
func (w *AttachmentCleanupSweep) Run(ctx context.Context) error {
	pass := &sweepPass{started: w.s.d.Clock.Now(), stopped: stoppedNone}
	ids, err := w.companies.CompanyIDs(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return w.finish(ctx, pass, 0, context.Canceled)
		}
		return w.finish(ctx, pass, 0, ErrAttachmentCleanupSweepIncomplete)
	}
	w.mu.Lock()
	start := w.start
	w.mu.Unlock()
	incomplete := false
	for _, id := range visitOrder(ids, start) {
		if ctx.Err() != nil {
			return w.finish(ctx, pass, len(ids), context.Canceled)
		}
		if err := w.sweepCompany(ctx, id, pass); err != nil {
			if ctx.Err() != nil {
				return w.finish(ctx, pass, len(ids), context.Canceled)
			}
			reason := failureReason(err)
			pass.failedCompany++
			attachmentCleanupSweepTotal.Add("company_failed", 1)
			w.s.d.Logger.WarnContext(ctx, "attachment cleanup sweep could not process a company", "event", "attachment_cleanup_sweep",
				"outcome", "company_failed", "tenant_id", id.String(), "reason", reason)
			incomplete = true
			if reason == "unavailable" {
				break // the others would fail the same way: one outage, one line
			}
		}
	}
	w.mu.Lock()
	w.start = nil
	if pass.cut != nil {
		next := nextStart(ids, *pass.cut)
		w.start = &next
	}
	w.mu.Unlock()
	if incomplete {
		return w.finish(ctx, pass, len(ids), ErrAttachmentCleanupSweepIncomplete)
	}
	return w.finish(ctx, pass, len(ids), nil)
}

// finish publishes the sample of the pass, or -1 if it is not complete, logs its summary and returns what Run returns.
func (w *AttachmentCleanupSweep) finish(ctx context.Context, pass *sweepPass, companies int, result error) error {
	outcome := "complete"
	switch {
	case errors.Is(result, context.Canceled):
		outcome = "canceled"
	case result != nil:
		outcome = "incomplete"
	}
	if result == nil {
		w.sample.Store(&backlogSample{pending: pass.pending, oldest: pass.oldest})
	} else {
		w.sample.Store(nil)
	}
	elapsed := w.s.d.Clock.Now().Sub(pass.started)
	logger := w.s.d.Logger.InfoContext
	if result != nil {
		logger = w.s.d.Logger.WarnContext
	}
	logger(context.WithoutCancel(ctx), "attachment cleanup sweep", "event", "attachment_cleanup_sweep", "outcome", outcome, "companies", companies,
		"cleaned", pass.cleaned, "failed", pass.failedRows, "pending", pass.pending, "stopped", string(pass.stopped), "duration_ms", elapsed.Milliseconds())
	return result
}

// failureReason is the closed vocabulary a failed company is logged with; the text of the error never is.
func failureReason(err error) string {
	switch mapped := db.MapError(err); {
	case errors.Is(mapped, db.ErrUnavailable):
		return "unavailable"
	case errors.Is(mapped, db.ErrCanceled), errors.Is(mapped, context.Canceled):
		return "canceled"
	case errors.Is(mapped, db.ErrPrivilege):
		return "privilege"
	default:
		return "error"
	}
}

// sweepCompany measures a company and, while the pass may still delete, cleans its candidates one by one, outside any transaction
// that reads. The sample of the company is what is left after that.
func (w *AttachmentCleanupSweep) sweepCompany(ctx context.Context, tenantID uuid.UUID, pass *sweepPass) error {
	deleting := pass.stopped == stoppedNone && !w.budgetSpent(pass)
	if !deleting && pass.stopped == stoppedNone {
		stopPass(pass, stoppedBudget, tenantID)
	}
	var backlog store.AttachmentCleanupBacklogRow
	var candidates []store.ListAttachmentCleanupCandidatesRow
	cutoff := storedInstant(w.s.d.Clock.Now().Add(-attachmentCleanupGrace))
	err := w.s.d.Runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		var err error
		if backlog, err = q.AttachmentCleanupBacklog(ctx, tenantID); err != nil {
			return db.MapError(err)
		}
		if !deleting {
			return nil
		}
		candidates, err = q.ListAttachmentCleanupCandidates(ctx, store.ListAttachmentCleanupCandidatesParams{TenantID: tenantID, Cutoff: &cutoff, RowLimit: attachmentCleanupBatch})
		return db.MapError(err)
	})
	if err != nil {
		return err
	}
	cleanedHere := 0
	for _, row := range candidates {
		if ctx.Err() != nil || pass.stopped != stoppedNone {
			break
		}
		now := storedInstant(w.s.d.Clock.Now())
		switch w.s.cleanUpObject(ctx, tenantID, row.ProjectID, row.ID, row.ObjectKey, now, "sweep", "sweep_record") {
		case cleanupDeleteFailed:
			pass.failedRows++
			attachmentCleanupSweepTotal.Add("delete_failed", 1)
			if pass.deleteStreak++; pass.deleteStreak >= attachmentCleanupMaxFailures {
				stopPass(pass, stoppedStore, tenantID)
			}
		case cleanupRecordFailed:
			pass.failedRows++
			pass.deleteStreak = 0
			attachmentCleanupSweepTotal.Add("record_failed", 1)
		case cleanupRecorded:
			pass.deleteStreak = 0
			cleanedHere++
			pass.cleaned++
			attachmentCleanupSweepTotal.Add("cleaned", 1)
		case cleanupAlreadyRecorded:
			pass.deleteStreak = 0 // someone else recorded it first: not an error and not counted
		}
		if pass.stopped == stoppedNone && w.budgetSpent(pass) {
			stopPass(pass, stoppedBudget, tenantID)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if cleanedHere > 0 {
		err := w.s.d.Runner.InTenantTx(ctx, tenantID, func(ctx context.Context, tx db.Tx) error {
			var err error
			backlog, err = store.New(tx).AttachmentCleanupBacklog(ctx, tenantID)
			return db.MapError(err)
		})
		if err != nil {
			return err
		}
	}
	pass.pending += backlog.Pending
	if oldest, ok := backlog.OldestRemovedAt.(time.Time); ok && backlog.Pending > 0 && (!pass.hasOldest || oldest.Before(pass.oldest)) {
		pass.oldest, pass.hasOldest = oldest, true
	}
	return nil
}

func (w *AttachmentCleanupSweep) budgetSpent(pass *sweepPass) bool {
	return w.s.d.Clock.Now().Sub(pass.started) >= attachmentCleanupBudget
}

// stop cuts the deleting of the pass, once, in the company where the reason showed up.
func stopPass(pass *sweepPass, reason stopReason, tenantID uuid.UUID) {
	pass.stopped, pass.cut = reason, &tenantID
}

// visitOrder is the order in which a pass visits the companies: from the first id that is not below start, around the list. A nil
// start, or one above every id, begins at the first company. ids is ordered.
func visitOrder(ids []uuid.UUID, start *uuid.UUID) []uuid.UUID {
	if len(ids) == 0 {
		return nil
	}
	at := 0
	if start != nil {
		for at < len(ids) && bytes.Compare(ids[at][:], start[:]) < 0 {
			at++
		}
		if at == len(ids) {
			at = 0
		}
	}
	return append(append([]uuid.UUID{}, ids[at:]...), ids[:at]...)
}

// nextStart is where the pass that follows a cut in company cut begins: the company after it, so the one of the cut is visited last.
func nextStart(ids []uuid.UUID, cut uuid.UUID) uuid.UUID {
	for _, id := range ids {
		if bytes.Compare(id[:], cut[:]) > 0 {
			return id
		}
	}
	return ids[0]
}
