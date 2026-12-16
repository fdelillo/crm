//go:build integration

package project_test

import (
	"bytes"
	"context"
	"errors"
	"expvar"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// The hourly cleanup of retired attachments (ADR-037). The companies of a test are listed by a fake directory so that the rows other
// tests left in the shared database never take part; everything else is real: the database with its roles and RLS, MinIO, the service.

// fakeCompanies is the CompanyDirectory of the tests: the companies the test created, or a failure.
type fakeCompanies struct {
	mu    sync.Mutex
	ids   []uuid.UUID
	err   error
	calls int
}

func (f *fakeCompanies) CompanyIDs(context.Context) ([]uuid.UUID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return slices.Clone(f.ids), nil
}

func sortedIDs(ids ...uuid.UUID) []uuid.UUID {
	out := slices.Clone(ids)
	slices.SortFunc(out, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	return out
}

func directoryOf(envs ...*env) *fakeCompanies {
	ids := make([]uuid.UUID, len(envs))
	for i, e := range envs {
		ids[i] = e.co.ID
	}
	return &fakeCompanies{ids: sortedIDs(ids...)}
}

// spyRunner decorates the transaction runner of a service: it notes every transaction in order, can refuse the transactions of a
// company, can break the write that records a confirmed Delete, and counts the records that changed a row. Nothing else changes: the
// SQL, the roles and the policies are the real ones.
type spyRunner struct {
	db.TxRunner
	mu         sync.Mutex
	events     []string
	failTenant map[uuid.UUID]error
	failMark   atomic.Bool
	marked     atomic.Int32
	systemTxs  atomic.Int32
}

func newSpyRunner(inner db.TxRunner) *spyRunner {
	return &spyRunner{TxRunner: inner, failTenant: map[uuid.UUID]error{}}
}

func (r *spyRunner) note(event string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

func (r *spyRunner) noted() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.events)
}

// notedSince is what happened after the first n events: the test calls noted() before the pass and ignores its own setup.
func (r *spyRunner) notedSince(n int) []string { return r.noted()[n:] }

func (r *spyRunner) tenantTxsSince(n int, id uuid.UUID) int {
	count := 0
	for _, ev := range r.notedSince(n) {
		if ev == "tx:"+id.String() {
			count++
		}
	}
	return count
}

func (r *spyRunner) refuse(id uuid.UUID, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failTenant[id] = err
}

func (r *spyRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	r.mu.Lock()
	err := r.failTenant[id]
	r.mu.Unlock()
	r.note("tx:" + id.String())
	if err != nil {
		return err
	}
	return r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error { return fn(ctx, &spyTx{Tx: tx, owner: r}) })
}

func (r *spyRunner) InSystemTx(ctx context.Context, role db.SystemRole, fn func(context.Context, db.Tx) error) error {
	r.systemTxs.Add(1)
	r.note("system")
	return r.TxRunner.InSystemTx(ctx, role, fn)
}

type spyTx struct {
	db.Tx
	owner *spyRunner
}

func (tx *spyTx) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if !strings.Contains(sql, "SET object_deleted_at") {
		return tx.Tx.Exec(ctx, sql, args...)
	}
	if tx.owner.failMark.Load() {
		return pgconn.CommandTag{}, db.ErrUnavailable
	}
	tag, err := tx.Tx.Exec(ctx, sql, args...)
	if err == nil && tag.RowsAffected() == 1 {
		tx.owner.marked.Add(1)
	}
	return tag, err
}

// sweepRig is a company whose service has its attachments in MinIO through a faultStorage and its transactions through a spyRunner.
type sweepRig struct {
	*env
	fault *faultStorage
	logs  *lockedBuffer
	spy   *spyRunner
}

func newSweepRig(t *testing.T) *sweepRig {
	t.Helper()
	spy := newSpyRunner(testRunner(t))
	e, fault, logs := newAttachmentEnv(t, func(d *project.Deps) { d.Runner = spy })
	return &sweepRig{env: e, fault: fault, logs: logs, spy: spy}
}

// pendingFile is a retired file whose object is still in the store.
type pendingFile struct {
	ID  uuid.UUID
	Key string
}

// retired uploads a file and marks it retired at the given instant without touching the store: the state a retirement leaves
// when nothing came after its COMMIT, or when its Delete failed.
func (e *env) retired(projectID uuid.UUID, at time.Time) pendingFile {
	e.t.Helper()
	res := e.mustUpload(projectID, filefixture.PDF())
	e.exec(`UPDATE app.project_attachments SET removed_at = $2, removed_by_user_id = $3 WHERE id = $1`, res.Attachment.ID, at, e.co.Admin.UserID)
	return pendingFile{ID: res.Attachment.ID, Key: e.attachmentRow(res.Attachment.ID).ObjectKey}
}

func (e *env) markCleaned(id uuid.UUID) {
	e.t.Helper()
	e.exec(`UPDATE app.project_attachments SET object_deleted_at = removed_at WHERE id = $1`, id)
}

func sweepCounter(key string) int64 {
	return expvar.Get("attachment_cleanup_sweep_total").(*expvar.Map).Get(key).(*expvar.Int).Value()
}

// deleteTransfers is every Delete the store of the module has counted, whatever its outcome.
func deleteTransfers() int64 {
	var n int64
	expvar.Get("attachment_transfer_total").(*expvar.Map).Do(func(kv expvar.KeyValue) {
		if strings.HasPrefix(kv.Key, "delete/") {
			n += kv.Value.(*expvar.Int).Value()
		}
	})
	return n
}

func transferCount(key string) int64 {
	v := expvar.Get("attachment_transfer_total").(*expvar.Map).Get(key)
	if v == nil {
		return 0
	}
	return v.(*expvar.Int).Value()
}

func gauge(t *testing.T, name string) float64 {
	t.Helper()
	v := expvar.Get(name)
	if v == nil {
		t.Fatalf("the gauge %s is not published", name)
	}
	f, err := strconv.ParseFloat(v.String(), 64)
	if err != nil {
		t.Fatalf("the gauge %s = %q: %v", name, v.String(), err)
	}
	return f
}

func linesWith(logs *lockedBuffer, needle string) []string {
	var out []string
	for _, line := range strings.Split(logs.String(), "\n") {
		if strings.Contains(line, needle) {
			out = append(out, line)
		}
	}
	return out
}

func summaryOf(t *testing.T, logs *lockedBuffer) string {
	t.Helper()
	lines := linesWith(logs, "event=attachment_cleanup_sweep")
	if len(lines) != 1 {
		t.Fatalf("%d summary lines of the sweep, want 1:\n%s", len(lines), logs.String())
	}
	return lines[0]
}

var uuidPattern = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)

func runSweep(t *testing.T, s *project.AttachmentCleanupSweep) error {
	t.Helper()
	return s.Run(context.Background())
}

// rendezvous makes the first two Delete of a key wait for each other, so two cleaners are inside the same Delete at once.
type rendezvous struct {
	mu    sync.Mutex
	seen  map[string]int
	gates map[string]chan struct{}
}

func newRendezvous() *rendezvous {
	return &rendezvous{seen: map[string]int{}, gates: map[string]chan struct{}{}}
}

func (r *rendezvous) meet(key string) {
	r.mu.Lock()
	gate, ok := r.gates[key]
	if !ok {
		gate = make(chan struct{})
		r.gates[key] = gate
	}
	r.seen[key]++
	if r.seen[key] == 2 {
		close(gate)
	}
	r.mu.Unlock()
	select {
	case <-gate:
	case <-time.After(10 * time.Second):
	}
}

func (r *rendezvous) times(key string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seen[key]
}

// T-004-B609 (case 1; NFR-004, ADR-037, ADR-036): a process that stops after the COMMIT of a retirement and before its Delete leaves
// no event and no counter; another process finds the file by its own means and finishes the cleanup.
func TestAttachmentCleanupSweepFinishesARetirementCutBeforeTheDelete(t *testing.T) {
	e, fault, logs := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	file := e.mustUpload(p.ID, filefixture.PDF())
	fault.set(func(f *faultStorage) {
		f.beforeDelete = func(context.Context, string) { panic("the process stopped after the COMMIT") }
	})
	transfersBefore := deleteTransfers()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("the retirement did not stop before the Delete")
			}
		}()
		_ = e.remove(e.co.Admin, p.ID, file.Attachment.ID)
	}()

	row := e.attachmentRow(file.Attachment.ID)
	if row.RemovedAt == nil || row.ObjectDeletedAt != nil || !objectExists(t, fault.ObjectStorage, row.ObjectKey) {
		t.Fatalf("intermediate state = %+v, object present %v: want retired, cleanup pending, object in the store", row, objectExists(t, fault.ObjectStorage, row.ObjectKey))
	}
	if strings.Contains(logs.String(), "attachment_cleanup_failed") || deleteTransfers() != transfersBefore {
		t.Fatalf("the crash left a signal: delete transfers %d -> %d, log:\n%s", transfersBefore, deleteTransfers(), logs.String())
	}

	// Another process: a service of its own over the same database and the same store, with nothing of the first one in memory.
	otherLogs := &lockedBuffer{}
	other := e.withDeps(func(d *project.Deps) { d.Storage, d.Logger = fault.ObjectStorage, otherLogs.logger() })
	e.clk.Set(row.RemovedAt.Add(15 * time.Minute))
	cleaned := sweepCounter("cleaned")
	if err := runSweep(t, other.svc.AttachmentCleanupSweep(directoryOf(e))); err != nil {
		t.Fatalf("Run: %v", err)
	}
	done := e.attachmentRow(file.Attachment.ID)
	if objectExists(t, fault.ObjectStorage, row.ObjectKey) || done.ObjectDeletedAt == nil || !done.ObjectDeletedAt.Equal(e.clk.Now()) {
		t.Fatalf("after the sweep: %+v, want the object gone and object_deleted_at = %s", done, e.clk.Now())
	}
	if got := sweepCounter("cleaned") - cleaned; got != 1 {
		t.Fatalf("cleaned grew by %d, want 1", got)
	}
	if strings.Contains(otherLogs.String(), "attachment_cleanup_failed") {
		t.Fatalf("the recovery logged a failure:\n%s", otherLogs.String())
	}
	if line := summaryOf(t, otherLogs); !strings.Contains(line, "outcome=complete") || !strings.Contains(line, "cleaned=1") {
		t.Fatalf("summary = %s", line)
	}
}

// T-004-B609 (case 2; ADR-037 §4): a retirement that may still be finishing its own Delete is left alone for 15 minutes; the border
// is inclusive.
func TestAttachmentCleanupSweepLeavesRetirementsWithinTheGraceAlone(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	base := r.clk.Now()
	file := r.retired(p.ID, base)
	sweep := r.svc.AttachmentCleanupSweep(directoryOf(r.env))

	r.clk.Set(base.Add(14*time.Minute + 59*time.Second))
	if err := runSweep(t, sweep); err != nil {
		t.Fatal(err)
	}
	if keys := r.fault.deleteKeys(); len(keys) != 0 {
		t.Fatalf("a retirement of 14:59 was cleaned: %v", keys)
	}
	if row := r.attachmentRow(file.ID); row.ObjectDeletedAt != nil || !objectExists(t, r.fault.ObjectStorage, file.Key) {
		t.Fatalf("the row changed within the grace: %+v", row)
	}
	if got := gauge(t, "attachment_cleanup_pending"); got != 1 {
		t.Fatalf("the sample counts %v, want 1 (the one within the grace)", got)
	}

	r.clk.Set(base.Add(15 * time.Minute))
	if err := runSweep(t, sweep); err != nil {
		t.Fatal(err)
	}
	if row := r.attachmentRow(file.ID); row.ObjectDeletedAt == nil || objectExists(t, r.fault.ObjectStorage, file.Key) {
		t.Fatalf("a retirement of exactly 15:00 was not cleaned: %+v", row)
	}
}

// T-004-B609 (case 3; ADR-037 invariants 2 and 3): the sweep never deletes the object of a file that is not retired, and does not
// look at a file whose cleanup is already recorded.
func TestAttachmentCleanupSweepNeverTouchesActiveFiles(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	other, _ := r.base("Otra")
	base := r.clk.Now()
	active := r.mustUpload(p.ID, filefixture.PDF()).Attachment
	elsewhere := r.mustUpload(other.ID, filefixture.PDF()).Attachment
	cleaned := r.retired(p.ID, base)
	r.markCleaned(cleaned.ID)
	pending := r.retired(p.ID, base)
	r.clk.Set(base.Add(time.Hour))

	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	if keys := r.fault.deleteKeys(); !slices.Equal(keys, []string{pending.Key}) {
		t.Fatalf("deleted %v, want only the key of the pending retirement", keys)
	}
	for _, f := range []struct {
		name string
		proj uuid.UUID
		id   uuid.UUID
	}{{"the active file of the project", p.ID, active.ID}, {"the active file of another project", other.ID, elsewhere.ID}} {
		if _, data, err := r.download(r.co.Admin, f.proj, f.id, ""); err != nil || len(data) == 0 {
			t.Errorf("%s no longer downloads: %v", f.name, err)
		}
	}
	if !objectExists(t, r.fault.ObjectStorage, cleaned.Key) {
		t.Error("the sweep touched a file that was already recorded as cleaned")
	}
}

// T-004-B609 (case 4; ADR-037 §6): a Delete that failed during the retirement is retried by the next pass with no administrator.
func TestAttachmentCleanupSweepRetriesADeleteThatFailedBefore(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	file := r.mustUpload(p.ID, filefixture.PDF())
	r.fault.set(func(f *faultStorage) { f.deleteErr = objectstore.ErrUnavailable })
	if err := r.remove(r.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	r.fault.set(func(f *faultStorage) { f.deleteErr = nil })
	if !strings.Contains(r.logs.String(), "phase=retirement") {
		t.Fatalf("the failed Delete of the retirement left no event:\n%s", r.logs.String())
	}
	row := r.attachmentRow(file.Attachment.ID)
	r.clk.Set(row.RemovedAt.Add(16 * time.Minute))
	cleaned := sweepCounter("cleaned")
	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	if done := r.attachmentRow(file.Attachment.ID); done.ObjectDeletedAt == nil || objectExists(t, r.fault.ObjectStorage, row.ObjectKey) {
		t.Fatalf("the failed Delete was not retried: %+v", done)
	}
	if got := sweepCounter("cleaned") - cleaned; got != 1 {
		t.Fatalf("cleaned grew by %d, want 1", got)
	}
}

// T-004-B609 (case 5; ADR-037 §6, invariant 3): a Delete the store did not confirm leaves the row exactly as it was, with an event
// that has the ids and no key, and the next pass cleans it.
func TestAttachmentCleanupSweepKeepsTheRowPendingWhenTheDeleteFails(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	base := r.clk.Now()
	file := r.retired(p.ID, base)
	row := r.attachmentRow(file.ID)
	r.clk.Set(base.Add(20 * time.Minute))
	sweep := r.svc.AttachmentCleanupSweep(directoryOf(r.env))
	r.fault.set(func(f *faultStorage) { f.deleteErr = objectstore.ErrUnavailable })
	failedTransfers, failedDeletes := transferCount("delete/failed"), sweepCounter("delete_failed")

	if err := runSweep(t, sweep); err != nil {
		t.Fatalf("a Delete that fails is recoverable and not an incomplete run: %v", err)
	}
	if after := r.attachmentRow(file.ID); after.ObjectDeletedAt != nil || !after.RemovedAt.Equal(*row.RemovedAt) || !objectExists(t, r.fault.ObjectStorage, file.Key) {
		t.Fatalf("the row or the object changed after a failed Delete: %+v", after)
	}
	events := linesWith(r.logs, "event=attachment_cleanup_failed")
	if len(events) != 1 {
		t.Fatalf("%d failure events, want 1:\n%s", len(events), r.logs.String())
	}
	for _, want := range []string{"phase=sweep", "reason=unavailable", "tenant_id=" + r.co.ID.String(), "project_id=" + p.ID.String(), "attachment_id=" + file.ID.String()} {
		if !strings.Contains(events[0], want) {
			t.Errorf("the event lacks %q: %s", want, events[0])
		}
	}
	for _, secret := range []string{file.Key, "attachments/", "request_id"} {
		if strings.Contains(events[0], secret) {
			t.Errorf("the event carries %q: %s", secret, events[0])
		}
	}
	if got := transferCount("delete/failed") - failedTransfers; got != 1 {
		t.Errorf("delete/failed grew by %d, want 1", got)
	}
	if got := sweepCounter("delete_failed") - failedDeletes; got != 1 {
		t.Errorf("delete_failed grew by %d, want 1", got)
	}

	r.fault.set(func(f *faultStorage) { f.deleteErr = nil })
	if err := runSweep(t, sweep); err != nil {
		t.Fatal(err)
	}
	if after := r.attachmentRow(file.ID); after.ObjectDeletedAt == nil || objectExists(t, r.fault.ObjectStorage, file.Key) {
		t.Fatalf("the next pass did not clean the file: %+v", after)
	}
}

// T-004-B609 (case 6; ADR-037 §6): a Delete the store confirmed whose record could not be written is repeated by the next pass,
// which is harmless because the Delete is idempotent.
func TestAttachmentCleanupSweepRecordsAConfirmedDeleteOnTheNextRun(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	base := r.clk.Now()
	file := r.retired(p.ID, base)
	r.clk.Set(base.Add(20 * time.Minute))
	sweep := r.svc.AttachmentCleanupSweep(directoryOf(r.env))
	r.spy.failMark.Store(true)
	recordFailed, cleaned := sweepCounter("record_failed"), sweepCounter("cleaned")

	if err := runSweep(t, sweep); err != nil {
		t.Fatalf("a record that fails is recoverable and not an incomplete run: %v", err)
	}
	if row := r.attachmentRow(file.ID); row.ObjectDeletedAt != nil || objectExists(t, r.fault.ObjectStorage, file.Key) {
		t.Fatalf("after the failed record: %+v, want the object deleted and the row still pending", row)
	}
	if events := linesWith(r.logs, "phase=sweep_record"); len(events) != 1 || !strings.Contains(events[0], "attachment_id="+file.ID.String()) {
		t.Fatalf("events of the failed record = %v", events)
	}
	if got := sweepCounter("record_failed") - recordFailed; got != 1 {
		t.Fatalf("record_failed grew by %d, want 1", got)
	}

	r.spy.failMark.Store(false)
	if err := runSweep(t, sweep); err != nil {
		t.Fatal(err)
	}
	if keys := r.fault.deleteKeys(); len(keys) != 2 {
		t.Fatalf("Delete calls = %v, want the same key twice", keys)
	}
	if row := r.attachmentRow(file.ID); row.ObjectDeletedAt == nil {
		t.Fatalf("the next pass did not record the cleanup: %+v", row)
	}
	if got := sweepCounter("cleaned") - cleaned; got != 1 {
		t.Fatalf("cleaned grew by %d, want 1", got)
	}
}

// T-004-B609 (case 7; ADR-037 §6, §7): three Delete failures in a row mean the store is most likely down, so the pass stops deleting
// and still measures every company.
func TestAttachmentCleanupSweepStopsDeletingAfterThreeFailuresInARow(t *testing.T) {
	r := newSweepRig(t)
	sib := r.sibling()
	// The companies in the order the sweep visits them.
	ordered := []*env{r.env, sib}
	if bytes.Compare(sib.co.ID[:], r.co.ID[:]) < 0 {
		ordered = []*env{sib, r.env}
	}
	base := r.clk.Now()
	pa, _ := ordered[0].base("Casa A")
	pb, _ := ordered[1].base("Casa B")
	for range 5 {
		ordered[0].retired(pa.ID, base)
	}
	for range 2 {
		ordered[1].retired(pb.ID, base)
	}
	r.clk.Set(base.Add(20 * time.Minute))
	r.fault.set(func(f *faultStorage) { f.deleteErr = objectstore.ErrUnavailable })

	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(ordered...))); err != nil {
		t.Fatal(err)
	}
	keys := r.fault.deleteKeys()
	if len(keys) != 3 {
		t.Fatalf("%d Delete calls, want exactly 3: %v", len(keys), keys)
	}
	for _, k := range keys {
		if !strings.HasPrefix(k, "tenants/"+ordered[0].co.ID.String()+"/") {
			t.Fatalf("the key %s is not of the first company", k)
		}
	}
	if line := summaryOf(t, r.logs); !strings.Contains(line, "stopped=store") || !strings.Contains(line, "pending=7") {
		t.Fatalf("summary = %s, want stopped=store and pending=7", line)
	}
	if got := gauge(t, "attachment_cleanup_pending"); got != 7 {
		t.Fatalf("the sample counts %v, want 7: everything is measured even when the deleting stopped", got)
	}
}

// T-004-B609 (case 8; ADR-037 §7): a pass takes at most 50 rows of a company, the oldest retirement first.
func TestAttachmentCleanupSweepTakesAtMostFiftyOldestFirst(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	base := r.clk.Now()
	const total = 51
	byAge := make([]pendingFile, total) // oldest retirement first; created in the opposite order
	for i := range total {
		byAge[total-1-i] = r.retired(p.ID, base.Add(time.Duration(total-i)*time.Second))
	}
	r.clk.Set(base.Add(2 * time.Hour))

	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	want := make([]string, 0, 50)
	for _, f := range byAge[:50] {
		want = append(want, f.Key)
	}
	if got := r.fault.deleteKeys(); !slices.Equal(got, want) {
		t.Fatalf("Delete order differs: got %d calls, want the 50 oldest in order of removed_at", len(got))
	}
	if row := r.attachmentRow(byAge[50].ID); row.ObjectDeletedAt != nil {
		t.Fatalf("the newest retirement was cleaned too: %+v", row)
	}
	if got := gauge(t, "attachment_cleanup_pending"); got != 1 {
		t.Fatalf("the sample counts %v, want 1", got)
	}
}

// T-004-B609 (case 9; ADR-037 §7): the budget for deleting is 60 s of the injected clock; the pass stops deleting and keeps measuring.
func TestAttachmentCleanupSweepStopsAtTheDeleteBudget(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	base := r.clk.Now()
	for range 3 {
		r.retired(p.ID, base)
	}
	r.clk.Set(base.Add(20 * time.Minute))
	r.fault.set(func(f *faultStorage) {
		f.beforeDelete = func(context.Context, string) { r.clk.Set(r.clk.Now().Add(61 * time.Second)) }
	})

	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	if keys := r.fault.deleteKeys(); len(keys) != 1 {
		t.Fatalf("%d Delete calls, want 1", len(keys))
	}
	if line := summaryOf(t, r.logs); !strings.Contains(line, "stopped=budget") || !strings.Contains(line, "cleaned=1") {
		t.Fatalf("summary = %s", line)
	}
	if got := gauge(t, "attachment_cleanup_pending"); got != 2 {
		t.Fatalf("the sample counts %v, want 2", got)
	}
}

// T-004-B609 (case 10; ADR-037 §7): after the deleting was cut, the next pass starts with the company that follows the one of the
// cut, so a company whose keys always fail cannot leave the rest without cleanup.
func TestAttachmentCleanupSweepDoesNotLetOneCompanyStarveTheOthers(t *testing.T) {
	r := newSweepRig(t)
	sib := r.sibling()
	ordered := []*env{r.env, sib}
	if bytes.Compare(sib.co.ID[:], r.co.ID[:]) < 0 {
		ordered = []*env{sib, r.env}
	}
	base := r.clk.Now()
	pa, _ := ordered[0].base("Casa A")
	pb, _ := ordered[1].base("Casa B")
	failing := map[string]bool{}
	for range 3 {
		failing[ordered[0].retired(pa.ID, base).Key] = true
	}
	healthy := ordered[1].retired(pb.ID, base)
	r.clk.Set(base.Add(20 * time.Minute))
	r.fault.set(func(f *faultStorage) {
		f.deleteFail = func(key string) error {
			if failing[key] {
				return objectstore.ErrUnavailable
			}
			return nil
		}
	})
	sweep := r.svc.AttachmentCleanupSweep(directoryOf(ordered...))

	for pass := 1; pass <= 2; pass++ {
		if err := runSweep(t, sweep); err != nil {
			t.Fatalf("pass %d: %v", pass, err)
		}
	}
	if ordered[1].attachmentRow(healthy.ID).ObjectDeletedAt == nil {
		t.Fatal("the company after the failing one was not cleaned by the second pass")
	}
	if objectExists(t, r.fault.ObjectStorage, healthy.Key) {
		t.Fatal("the object of the healthy company is still in the store after two passes")
	}
	for key := range failing {
		if !objectExists(t, r.fault.ObjectStorage, key) {
			t.Fatalf("the object %s of the failing company was deleted", key)
		}
	}
}

// T-004-B609 (case 11; ADR-037 §3, invariant 4): every Delete belongs to the company of the transaction that read the row, no
// transaction crosses from one company to another, and the sweep opens no transaction as a system role itself.
func TestAttachmentCleanupSweepKeepsEachCompanyInItsOwnTransactions(t *testing.T) {
	r := newSweepRig(t)
	sib := r.sibling()
	base := r.clk.Now()
	pa, _ := r.base("Casa A")
	pb, _ := sib.base("Casa B")
	fileA, fileB := r.retired(pa.ID, base), sib.retired(pb.ID, base)
	r.clk.Set(base.Add(20 * time.Minute))
	r.fault.set(func(f *faultStorage) {
		f.beforeDelete = func(_ context.Context, key string) { r.spy.note("delete:" + key) }
	})

	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env, sib))); err != nil {
		t.Fatal(err)
	}
	current, deleted := "", 0
	for _, ev := range r.spy.noted() {
		switch {
		case strings.HasPrefix(ev, "tx:"):
			current = strings.TrimPrefix(ev, "tx:")
		case strings.HasPrefix(ev, "delete:"):
			deleted++
			if key := strings.TrimPrefix(ev, "delete:"); !strings.HasPrefix(key, "tenants/"+current+"/") {
				t.Errorf("the key %s was deleted in the transaction of company %s", key, current)
			}
		case ev == "system":
			t.Error("the sweep opened a transaction as a system role")
		}
	}
	if deleted != 2 || r.attachmentRow(fileA.ID).ObjectDeletedAt == nil || sib.attachmentRow(fileB.ID).ObjectDeletedAt == nil {
		t.Fatalf("deleted %d keys; both files must be cleaned", deleted)
	}
	var visible int
	err := testRunner(t).InTenantTx(context.Background(), r.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM app.project_attachments WHERE tenant_id = $1`, sib.co.ID).Scan(&visible)
	})
	if err != nil || visible != 0 {
		t.Fatalf("the role of one company sees %d rows of the other, %v", visible, err)
	}
}

// T-004-B609 (case 12; NFR-002, ADR-037 invariant 5): no connection of the pool is held while the sweep talks to the store.
func TestAttachmentCleanupSweepHoldsNoConnectionWhileTalkingToTheStore(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	base := r.clk.Now()
	for range 3 {
		r.retired(p.ID, base)
	}
	r.clk.Set(base.Add(20 * time.Minute))
	var mu sync.Mutex
	var seen []int32
	r.fault.set(func(f *faultStorage) {
		f.beforeDelete = func(context.Context, string) {
			mu.Lock()
			defer mu.Unlock()
			seen = append(seen, acquiredConnections(t))
		}
	})
	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 3 {
		t.Fatalf("%d Delete calls observed, want 3", len(seen))
	}
	for i, n := range seen {
		if n != 0 {
			t.Errorf("Delete %d ran with %d connections held", i+1, n)
		}
	}
}

// T-004-B609 (case 13; ADR-037 §10): a canceled run finishes the row it is cleaning, with a Delete and a record that do not depend on
// the cancellation, and does nothing more.
func TestAttachmentCleanupSweepFinishesTheRowInFlightWhenCanceled(t *testing.T) {
	r := newSweepRig(t)
	sib := r.sibling()
	ordered := []*env{r.env, sib}
	if bytes.Compare(sib.co.ID[:], r.co.ID[:]) < 0 {
		ordered = []*env{sib, r.env}
	}
	base := r.clk.Now()
	pa, _ := ordered[0].base("Casa A")
	pb, _ := ordered[1].base("Casa B")
	var files []pendingFile
	for range 2 {
		files = append(files, ordered[0].retired(pa.ID, base))
	}
	files = append(files, ordered[1].retired(pb.ID, base))
	r.clk.Set(base.Add(20 * time.Minute))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var once sync.Once
	r.fault.set(func(f *faultStorage) { f.beforeDelete = func(context.Context, string) { once.Do(cancel) } })

	err := r.svc.AttachmentCleanupSweep(directoryOf(ordered...)).Run(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want context.Canceled", err)
	}
	keys := r.fault.deleteKeys()
	if len(keys) != 1 {
		t.Fatalf("%d Delete calls after the cancellation, want 1: %v", len(keys), keys)
	}
	done := 0
	for i, f := range files {
		owner := ordered[0]
		if i == 2 {
			owner = ordered[1]
		}
		row := owner.attachmentRow(f.ID)
		if row.ObjectDeletedAt != nil {
			done++
			if f.Key != keys[0] || objectExists(t, r.fault.ObjectStorage, f.Key) {
				t.Errorf("the file recorded as cleaned is not the one deleted, or its object is still there")
			}
		}
	}
	if done != 1 {
		t.Fatalf("%d rows recorded, want exactly the one in flight", done)
	}
	if line := summaryOf(t, r.logs); !strings.Contains(line, "outcome=canceled") {
		t.Fatalf("summary = %s", line)
	}
	if gauge(t, "attachment_cleanup_pending") != -1 || gauge(t, "attachment_cleanup_oldest_pending_seconds") != -1 {
		t.Fatal("a canceled run published a sample")
	}
}

// T-004-B609 (case 14; ADR-037 §9): two replicas, or a replica and an administrator that resends the DELETE, may delete the same
// object at once; the row is recorded once.
func TestAttachmentCleanupSweepCleansEachRowOnceAcrossReplicas(t *testing.T) {
	t.Run("two replicas", func(t *testing.T) {
		r := newSweepRig(t)
		p, _ := r.base("Casa")
		base := r.clk.Now()
		var files []pendingFile
		for range 10 {
			files = append(files, r.retired(p.ID, base))
		}
		r.clk.Set(base.Add(20 * time.Minute))
		gate := newRendezvous()
		r.fault.set(func(f *faultStorage) { f.beforeDelete = func(_ context.Context, key string) { gate.meet(key) } })
		replica := r.withDeps(func(d *project.Deps) { d.Runner, d.Storage, d.Logger = r.spy, r.fault, r.logs.logger() })
		cleaned := sweepCounter("cleaned")

		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i, svc := range []*project.Service{r.svc, replica.svc} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = svc.AttachmentCleanupSweep(directoryOf(r.env)).Run(context.Background())
			}()
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				t.Fatalf("a replica failed: %v", err)
			}
		}
		for _, f := range files {
			if gate.times(f.Key) != 2 {
				t.Fatalf("the two replicas did not delete %s at the same time (%d)", f.ID, gate.times(f.Key))
			}
			if r.attachmentRow(f.ID).ObjectDeletedAt == nil || objectExists(t, r.fault.ObjectStorage, f.Key) {
				t.Fatalf("the file %s is not clean", f.ID)
			}
		}
		if got := sweepCounter("cleaned") - cleaned; got != 10 {
			t.Errorf("cleaned grew by %d, want exactly 10", got)
		}
		if got := r.spy.marked.Load(); got != 10 {
			t.Errorf("%d records changed a row, want 10", got)
		}
		if strings.Contains(r.logs.String(), "attachment_cleanup_failed") {
			t.Errorf("a duplicate Delete logged a failure:\n%s", r.logs.String())
		}
	})
	t.Run("a sweep and a resent DELETE", func(t *testing.T) {
		r := newSweepRig(t)
		p, _ := r.base("Casa")
		base := r.clk.Now()
		file := r.retired(p.ID, base)
		r.clk.Set(base.Add(20 * time.Minute))
		gate := newRendezvous()
		r.fault.set(func(f *faultStorage) { f.beforeDelete = func(_ context.Context, key string) { gate.meet(key) } })

		var wg sync.WaitGroup
		var sweepErr, removeErr error
		wg.Add(2)
		go func() {
			defer wg.Done()
			sweepErr = r.svc.AttachmentCleanupSweep(directoryOf(r.env)).Run(context.Background())
		}()
		go func() {
			defer wg.Done()
			removeErr = r.remove(r.co.Admin, p.ID, file.ID)
		}()
		wg.Wait()
		if sweepErr != nil || removeErr != nil {
			t.Fatalf("sweep: %v, DELETE: %v", sweepErr, removeErr)
		}
		if gate.times(file.Key) != 2 || r.attachmentRow(file.ID).ObjectDeletedAt == nil || objectExists(t, r.fault.ObjectStorage, file.Key) {
			t.Fatalf("the sweep and the DELETE did not both clean the row (%d)", gate.times(file.Key))
		}
		if got := r.spy.marked.Load(); got != 1 {
			t.Errorf("%d records changed the row, want exactly 1", got)
		}
		if strings.Contains(r.logs.String(), "attachment_cleanup_failed") {
			t.Errorf("a duplicate Delete logged a failure:\n%s", r.logs.String())
		}
	})
}

// ADR-037 §4: a company with nothing pending costs one transaction.
func TestAttachmentCleanupSweepCostsOneTransactionForACompanyWithoutPending(t *testing.T) {
	r := newSweepRig(t)
	p, _ := r.base("Casa")
	r.mustUpload(p.ID, filefixture.PDF())
	r.clk.Set(r.clk.Now().Add(time.Hour))
	setup := len(r.spy.noted())
	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	if n := r.spy.tenantTxsSince(setup, r.co.ID); n != 1 {
		t.Fatalf("%d transactions for a company without pending, want 1", n)
	}
	if got := gauge(t, "attachment_cleanup_pending"); got != 0 {
		t.Fatalf("the sample counts %v, want 0", got)
	}
}

// T-004-B610 (case 4; ADR-037 §6, invariant 7): a company that cannot be processed is isolated, the others are cleaned, and the
// gauges say "no data" instead of a partial number.
func TestAttachmentCleanupGaugesAreUnknownWhenACompanyFails(t *testing.T) {
	r := newSweepRig(t)
	broken := r.sibling()
	p, _ := r.base("Casa")
	base := r.clk.Now()
	file := r.retired(p.ID, base)
	r.clk.Set(base.Add(20 * time.Minute))
	r.spy.refuse(broken.co.ID, db.ErrPrivilege)
	failed := sweepCounter("company_failed")

	err := r.svc.AttachmentCleanupSweep(directoryOf(r.env, broken)).Run(context.Background())
	if !errors.Is(err, project.ErrAttachmentCleanupSweepIncomplete) || err.Error() != project.ErrAttachmentCleanupSweepIncomplete.Error() {
		t.Fatalf("Run = %v, want the incomplete sentinel with its fixed text", err)
	}
	if row := r.attachmentRow(file.ID); row.ObjectDeletedAt == nil {
		t.Fatal("the failure of one company stopped the cleanup of another")
	}
	if gauge(t, "attachment_cleanup_pending") != -1 || gauge(t, "attachment_cleanup_oldest_pending_seconds") != -1 {
		t.Fatal("the gauges published a partial sample")
	}
	if got := sweepCounter("company_failed") - failed; got != 1 {
		t.Fatalf("company_failed grew by %d, want 1", got)
	}
	for _, leak := range []string{broken.co.ID.String(), "db:", "privilege"} {
		if strings.Contains(err.Error(), leak) {
			t.Errorf("the error carries %q: %v", leak, err)
		}
	}
	lines := linesWith(r.logs, "outcome=company_failed")
	if len(lines) != 1 || !strings.Contains(lines[0], "tenant_id="+broken.co.ID.String()) || !strings.Contains(lines[0], "reason=privilege") {
		t.Fatalf("company failure lines = %v", lines)
	}
}

// T-004-B610 (case 5; ADR-037 §6): an unavailable database ends the pass: the other companies would fail the same way, and one outage
// leaves one line.
func TestAttachmentCleanupSweepStopsWhenTheDatabaseIsUnavailable(t *testing.T) {
	r := newSweepRig(t)
	b, c := r.sibling(), r.sibling()
	ordered := []*env{r.env, b, c}
	slices.SortFunc(ordered, func(x, y *env) int { return bytes.Compare(x.co.ID[:], y.co.ID[:]) })
	base := r.clk.Now()
	var files []pendingFile
	for _, e := range ordered[1:] {
		p, _ := e.base("Casa")
		files = append(files, e.retired(p.ID, base))
	}
	r.clk.Set(base.Add(20 * time.Minute))
	r.spy.refuse(ordered[0].co.ID, db.ErrUnavailable)

	setup := len(r.spy.noted())
	err := r.svc.AttachmentCleanupSweep(directoryOf(ordered...)).Run(context.Background())
	if !errors.Is(err, project.ErrAttachmentCleanupSweepIncomplete) {
		t.Fatalf("Run = %v", err)
	}
	for _, e := range ordered[1:] {
		if n := r.spy.tenantTxsSince(setup, e.co.ID); n != 0 {
			t.Errorf("%d transactions in a company after the database was unavailable", n)
		}
	}
	if len(r.fault.deleteKeys()) != 0 {
		t.Error("a company was cleaned after the database was unavailable")
	}
	lines := linesWith(r.logs, "outcome=company_failed")
	if len(lines) != 1 || !strings.Contains(lines[0], "reason=unavailable") {
		t.Fatalf("company failure lines = %v", lines)
	}
	if gauge(t, "attachment_cleanup_pending") != -1 || gauge(t, "attachment_cleanup_oldest_pending_seconds") != -1 {
		t.Fatal("the gauges published a number")
	}
	_ = files
}

// T-004-B610 (case 6; ADR-037 §6): with no list of companies nothing is touched and the gauges say "no data".
func TestAttachmentCleanupGaugesAreUnknownWhenTheCompaniesCannotBeListed(t *testing.T) {
	r := newSweepRig(t)
	dir := &fakeCompanies{err: errors.New("the directory is down: secret detail")}
	err := r.svc.AttachmentCleanupSweep(dir).Run(context.Background())
	if !errors.Is(err, project.ErrAttachmentCleanupSweepIncomplete) || strings.Contains(err.Error(), "secret") {
		t.Fatalf("Run = %v, want the sentinel with no text of the cause", err)
	}
	for _, ev := range r.spy.noted() {
		if strings.HasPrefix(ev, "tx:") {
			t.Fatalf("a company transaction ran with no list of companies: %v", r.spy.noted())
		}
	}
	if gauge(t, "attachment_cleanup_pending") != -1 || gauge(t, "attachment_cleanup_oldest_pending_seconds") != -1 {
		t.Fatal("the gauges are not -1")
	}
}

// T-004-B610 (case 7; ADR-037 §11): the summary of a pass has no id, and no line of the sweep carries a key, a digest, the content or
// the name of anything the user wrote.
func TestAttachmentCleanupSweepLogsASummaryWithoutIdentifiers(t *testing.T) {
	r := newSweepRig(t)
	const canary = "canario-del-barrido"
	p, _ := r.base(canary)
	res := r.mustUpload(p.ID, append(filefixture.PDF(), []byte(canary)...))
	good := r.mustUpload(p.ID, filefixture.PDF())
	base := r.clk.Now()
	for _, id := range []uuid.UUID{res.Attachment.ID, good.Attachment.ID} {
		r.exec(`UPDATE app.project_attachments SET removed_at = $2, removed_by_user_id = $3 WHERE id = $1`, id, base, r.co.Admin.UserID)
	}
	failing, working := r.attachmentRow(res.Attachment.ID), r.attachmentRow(good.Attachment.ID)
	r.clk.Set(base.Add(20 * time.Minute))
	r.fault.set(func(f *faultStorage) {
		f.deleteFail = func(key string) error {
			if key == failing.ObjectKey {
				return objectstore.ErrUnavailable
			}
			return nil
		}
	})

	if err := runSweep(t, r.svc.AttachmentCleanupSweep(directoryOf(r.env))); err != nil {
		t.Fatal(err)
	}
	line := summaryOf(t, r.logs)
	for _, want := range []string{"outcome=complete", "companies=1", "cleaned=1", "failed=1", "pending=1", "stopped=none", "duration_ms="} {
		if !strings.Contains(line, want) {
			t.Errorf("the summary lacks %q: %s", want, line)
		}
	}
	if uuidPattern.MatchString(line) || strings.Contains(line, "tenant_id") || strings.Contains(line, "request_id") || strings.Contains(line, "trace") {
		t.Errorf("the summary carries an identifier: %s", line)
	}
	for _, l := range linesWith(r.logs, "attachment_cleanup") {
		for _, secret := range []string{canary, failing.ObjectKey, working.ObjectKey, failing.SHA256, working.SHA256, "attachments/", "request_id", "project_trace"} {
			if strings.Contains(l, secret) {
				t.Errorf("a line of the sweep carries %q: %s", secret, l)
			}
		}
	}
}
