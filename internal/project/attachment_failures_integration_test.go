//go:build integration

package project_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"expvar"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/fdelillo/crm/internal/testsupport/s3test"
	"github.com/google/uuid"
)

var (
	errCommitLost     = fmt.Errorf("test: the answer of the commit was lost: %w", context.Canceled)
	errForcedRollback = errors.New("test: rollback instead of commit")
)

// commitFault says what the transaction that was armed does at its end: the function of the service ran to its end and then the
// connection "lost" the answer of COMMIT.
type commitFault string

const (
	commitConfirmed  commitFault = "confirmed"   // the commit happened and the service gets an error
	commitRolledBack commitFault = "rolled_back" // the transaction rolled back and the service gets an error
	commitUnknown    commitFault = "unknown"     // the service gets an error and cannot read the database afterwards
)

// uncertainRunner breaks the commit of the first transaction after arm(). The one after it is the reconciliation of the service:
// it reads normally, except for commitUnknown, where the database cannot be read.
type uncertainRunner struct {
	db.TxRunner
	fault commitFault
	armed atomic.Bool
	calls atomic.Int32 // transactions run since arm()
}

func (r *uncertainRunner) arm() { r.calls.Store(0); r.armed.Store(true) }

func (r *uncertainRunner) InTenantTx(ctx context.Context, id uuid.UUID, fn func(context.Context, db.Tx) error) error {
	if !r.armed.Load() {
		return r.TxRunner.InTenantTx(ctx, id, fn)
	}
	switch r.calls.Add(1) {
	case 1:
		err := r.TxRunner.InTenantTx(ctx, id, func(ctx context.Context, tx db.Tx) error {
			if err := fn(ctx, tx); err != nil {
				return err
			}
			if r.fault == commitRolledBack {
				return errForcedRollback
			}
			return nil
		})
		if err != nil && !errors.Is(err, errForcedRollback) {
			return err
		}
		return errCommitLost
	default:
		if r.fault == commitUnknown {
			return db.ErrUnavailable
		}
		return r.TxRunner.InTenantTx(ctx, id, fn)
	}
}

// newFaultEnv is an attachments environment whose runner can lose the answer of a commit, over the real store.
func newFaultEnv(t *testing.T, fault commitFault) (*env, *faultStorage, *lockedBuffer, *uncertainRunner) {
	t.Helper()
	var runner *uncertainRunner
	e, store, logs := newAttachmentEnv(t, func(d *project.Deps) {
		runner = &uncertainRunner{TxRunner: d.Runner, fault: fault}
		d.Runner = runner
	})
	return e, store, logs, runner
}

// T-004-B403 (004/DD-11, ADR-036, NFR-002): neither the store nor the database is held while the other runs: no connection of the
// pool is in use during a Put, a Get or a Delete.
func TestAttachmentStorageCallsHoldNoDatabaseConnection(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	var seen sync.Map
	check := func(call string) func(context.Context, string) {
		return func(context.Context, string) { seen.Store(call, acquiredConnections(t)) }
	}
	fault.set(func(f *faultStorage) {
		f.beforePut, f.beforeGet, f.beforeDelete = check("put"), check("get"), check("delete")
	})
	file := e.mustUpload(p.ID, filefixture.PDF())
	if _, _, err := e.download(e.co.Admin, p.ID, file.Attachment.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	for _, call := range []string{"put", "get", "delete"} {
		held, ok := seen.Load(call)
		if !ok || held.(int32) != 0 {
			t.Errorf("%s: %v connections in use while the store was called (seen: %v)", call, held, ok)
		}
	}
}

// T-004-B403 (004/US-6.5, DD-11): a Put that fails leaves no reference, no audit and no revision and is a recoverable error that a
// resend of the same request id resolves; a request that is canceled does the same and leaves the project readable.
func TestUploadAttachmentPutFailureLeavesNoReference(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	revision := e.revisionOf(p.ID)
	request := uuid.New()
	fault.set(func(f *faultStorage) { f.putErr = fmt.Errorf("%w: the store is down", objectstore.ErrUnavailable) })
	if _, err := e.uploadAs(e.co.Admin, p.ID, request, filefixture.PDF()); !errors.Is(err, objectstore.ErrUnavailable) {
		t.Fatalf("a Put that fails = %v, want the unavailable store", err)
	}
	if e.count("project_attachments") != 0 || e.auditRowsOf("project.attachment_added") != 0 || e.revisionOf(p.ID) != revision || len(fault.deleteKeys()) != 0 {
		t.Fatalf("a failed Put left rows: %d attachments, revision %d, deletes %v", e.count("project_attachments"), e.revisionOf(p.ID), fault.deleteKeys())
	}
	// The same request id, with the store back, is the upload that never happened.
	fault.set(func(f *faultStorage) { f.putErr = nil })
	got, err := e.uploadAs(e.co.Admin, p.ID, request, filefixture.PDF())
	if err != nil || got.ProjectRevision != revision+1 || e.count("project_attachments") != 1 {
		t.Fatalf("the resend = %+v, %v", got, err)
	}

	// A canceled request: the Put reports it and no reference is published.
	ctx, cancel := context.WithCancel(context.Background())
	fault.set(func(f *faultStorage) {
		f.putErr = context.Canceled
		f.beforePut = func(context.Context, string) { cancel() }
	})
	_, err = e.svc.UploadAttachment(ctx, e.co.Admin, p.ID, project.NewAttachment{RequestID: uuid.New(), Data: filefixture.PDF()}, e.meta)
	if !errors.Is(err, context.Canceled) || e.count("project_attachments") != 1 {
		t.Fatalf("a canceled request = %v, %d attachments", err, e.count("project_attachments"))
	}
	if _, err := e.svc.Get(context.Background(), e.co.Admin, p.ID); err != nil {
		t.Fatalf("the project is not readable after a canceled upload: %v", err)
	}
}

// T-004-B403 (004/US-6.5, DD-11): with the store down the notes and the project work, the files cannot be put or read, and the
// error says the store is unavailable; the real adapter against a port nobody listens on is the outage.
func TestAttachmentsWithTheStoreDownLeaveTheRestOfTheProjectWorking(t *testing.T) {
	e := newEnv(t, func(d *project.Deps) { d.Storage = s3test.Unreachable(t) })
	p, _ := e.base("Casa")
	if _, err := e.upload(p.ID, filefixture.PDF()); !errors.Is(err, objectstore.ErrUnavailable) {
		t.Fatalf("upload with the store down = %v, want objectstore.ErrUnavailable", err)
	}
	e.mustAddNote(p.ID, "La nota se guarda igual")
	if page := e.list(e.co.Admin, p.ID, project.Paging{}, false); len(page.Items) != 0 {
		t.Fatalf("list = %+v", page)
	}
	if e.count("project_attachments") != 0 {
		t.Fatal("an upload with the store down left a reference")
	}
	// A file that exists cannot be read while the store is down, and the error is the outage, never a 404.
	e.exec(`INSERT INTO app.project_attachments (id, tenant_id, project_id, author_user_id, object_key, content_type, size_bytes, sha256, request_id, request_hash)
		VALUES ($1, $2, $3, $4, $5, 'application/pdf', 10, repeat('a', 64), $6, repeat('b', 64))`,
		uuid.MustParse("00000000-0000-7000-8000-000000000001"), e.co.ID, p.ID, e.co.Admin.UserID,
		"tenants/"+e.co.ID.String()+"/projects/"+p.ID.String()+"/attachments/"+uuid.NewString()+".pdf", uuid.New())
	if _, _, err := e.download(e.co.Admin, p.ID, uuid.MustParse("00000000-0000-7000-8000-000000000001"), ""); !errors.Is(err, objectstore.ErrUnavailable) {
		t.Fatalf("download with the store down = %v, want objectstore.ErrUnavailable", err)
	}
}

// T-004-B403 (004/DD-11, ADR-036): when the audit fails after the Put the transaction rolls back, which is known, so the object
// is deleted; nothing of the upload remains: no reference, no audit, no revision. The same for an insert the database refuses.
func TestUploadAttachmentRollbackCompensatesTheObject(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	other, _ := e.base("Otra")
	revision := e.revisionOf(p.ID)
	broken := newEnvOn(e, failingAudit{})
	if _, err := broken.upload(p.ID, filefixture.PDF()); err == nil {
		t.Fatal("an upload with a failing audit succeeded")
	}
	puts := fault.putKeys()
	if len(puts) != 1 || len(fault.deleteKeys()) != 1 || fault.deleteKeys()[0] != puts[0] || objectExists(t, fault.ObjectStorage, puts[0]) {
		t.Fatalf("puts %v, deletes %v: the object of the rolled back upload must be deleted", puts, fault.deleteKeys())
	}
	if e.count("project_attachments") != 0 || e.auditRowsOf("project.attachment_added") != 0 || e.revisionOf(p.ID) != revision {
		t.Fatalf("a rolled back upload left rows: %d attachments, revision %d", e.count("project_attachments"), e.revisionOf(p.ID))
	}

	// The request id was taken by a file of another project while this one put its object: the insert is refused.
	taken := uuid.New()
	fault.set(func(f *faultStorage) {
		f.afterPut = func(context.Context, string) {
			f.afterPut = nil
			e.exec(`INSERT INTO app.project_attachments (tenant_id, project_id, author_user_id, object_key, content_type, size_bytes, sha256, request_id, request_hash)
				VALUES ($1, $2, $3, $4, 'application/pdf', 10, repeat('a', 64), $5, repeat('b', 64))`,
				e.co.ID, other.ID, e.co.Admin.UserID, "tenants/"+e.co.ID.String()+"/projects/"+other.ID.String()+"/attachments/"+uuid.NewString()+".pdf", taken)
		}
	})
	if _, err := e.uploadAs(e.co.Admin, p.ID, taken, filefixture.PDF()); !errors.Is(err, project.ErrRequestConflict) {
		t.Fatalf("the request id taken meanwhile = %v, want ErrRequestConflict", err)
	}
	puts = fault.putKeys()
	if len(puts) != 2 || len(fault.deleteKeys()) != 2 || fault.deleteKeys()[1] != puts[1] || objectExists(t, fault.ObjectStorage, puts[1]) {
		t.Fatalf("puts %v, deletes %v: the second object must be deleted too", puts, fault.deleteKeys())
	}
	if e.revisionOf(p.ID) != revision {
		t.Fatalf("revision = %d", e.revisionOf(p.ID))
	}
}

// T-004-B403 (004/DD-11, ADR-036, INV-14): the answer of COMMIT is lost. If the reread under the lock finds the reference with the
// key of this attempt, the upload happened: 201 with that result and the object is not deleted. If it finds no reference, the
// rollback is proved and only then the object is deleted. If the database cannot be read, nothing is proved: the object stays, the
// event says the outcome is unknown and the error is recoverable; the same request id then goes through.
func TestUploadAttachmentWithALostCommitAnswer(t *testing.T) {
	for _, fault := range []commitFault{commitConfirmed, commitRolledBack, commitUnknown} {
		t.Run(string(fault), func(t *testing.T) {
			e, store, logs, runner := newFaultEnv(t, fault)
			p, _ := e.base("Casa")
			revision := e.revisionOf(p.ID)
			request := uuid.New()
			store.set(func(f *faultStorage) { f.afterPut = func(context.Context, string) { runner.arm() } })
			data := filefixture.PNG(t, 7, 7)
			got, err := e.uploadAs(e.co.Admin, p.ID, request, data)
			if len(store.putKeys()) == 0 {
				t.Fatalf("no object was put: %v", err)
			}
			key := store.putKeys()[0]
			event := "event=project_commit_uncertain"
			switch fault {
			case commitConfirmed:
				if err != nil || got.Attachment.ID == uuid.Nil || got.ProjectRevision != revision+1 || e.count("project_attachments") != 1 {
					t.Fatalf("a confirmed commit = %+v, %v", got, err)
				}
				row := e.attachmentRow(got.Attachment.ID)
				if row.ObjectKey != key || !objectExists(t, store.ObjectStorage, key) || len(store.deleteKeys()) != 0 {
					t.Fatalf("the object of a confirmed upload: key %s, deletes %v", key, store.deleteKeys())
				}
				if !strings.Contains(logs.String(), "outcome=committed") {
					t.Fatalf("the event is missing: %s", logs.String())
				}
			case commitRolledBack:
				if !errors.Is(err, errCommitLost) || e.count("project_attachments") != 0 || e.revisionOf(p.ID) != revision {
					t.Fatalf("a rolled back commit = %+v, %v", got, err)
				}
				if dels := store.deleteKeys(); len(dels) != 1 || dels[0] != key || objectExists(t, store.ObjectStorage, key) {
					t.Fatalf("a proved rollback must delete the object: deletes %v", dels)
				}
				if !strings.Contains(logs.String(), "outcome=rolled_back") {
					t.Fatalf("the event is missing: %s", logs.String())
				}
			case commitUnknown:
				if !errors.Is(err, project.ErrOutcomeUnknown) || len(store.deleteKeys()) != 0 || !objectExists(t, store.ObjectStorage, key) {
					t.Fatalf("an unknown outcome = %v: deletes %v, object kept = %v", err, store.deleteKeys(), objectExists(t, store.ObjectStorage, key))
				}
				if !strings.Contains(logs.String(), "outcome=unknown") {
					t.Fatalf("the event is missing: %s", logs.String())
				}
				// What the commit did is still there to read, and the same request id resolves it.
				runner.armed.Store(false)
				again, err := e.uploadAs(e.co.Admin, p.ID, request, data)
				if err != nil || e.count("project_attachments") != 1 || again.ProjectRevision != revision+1 {
					t.Fatalf("the resend after an unknown outcome = %+v, %v (%d rows)", again, err, e.count("project_attachments"))
				}
			}
			if !strings.Contains(logs.String(), event) {
				t.Fatalf("no commit uncertain event in the log: %s", logs.String())
			}
			for _, secret := range []string{key, "attachments/", filefixtureDigest(data)} {
				if strings.Contains(logs.String(), secret) {
					t.Fatalf("the log carries %q: %s", secret, logs.String())
				}
			}
		})
	}
}

// T-004-B403 (004/DD-6, DD-11, ADR-036): the same request sent twice at once, with each attempt having put its own object, ends
// with one reference and one answer for both; the object that was not referenced is deleted and the referenced one never is.
func TestUploadAttachmentTwoAttemptsOfTheSameRequestKeepOneObject(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	request := uuid.New()
	data := filefixture.PNG(t, 9, 9)
	var arrived sync.WaitGroup
	arrived.Add(2)
	fault.set(func(f *faultStorage) {
		// Both attempts have put their object before either one goes to the database.
		f.afterPut = func(context.Context, string) { arrived.Done(); arrived.Wait() }
	})
	var wg sync.WaitGroup
	results := make([]project.AttachmentResult, 2)
	errs := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = e.uploadAs(e.co.Operator, p.ID, request, data)
		}()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || results[0].Attachment.ID != results[1].Attachment.ID {
		t.Fatalf("results %+v %+v, errors %v %v", results[0], results[1], errs[0], errs[1])
	}
	if e.count("project_attachments") != 1 || e.auditRowsOf("project.attachment_added") != 1 || e.revisionOf(p.ID) != 2 {
		t.Fatalf("%d rows, %d audits, revision %d", e.count("project_attachments"), e.auditRowsOf("project.attachment_added"), e.revisionOf(p.ID))
	}
	puts, deletes := fault.putKeys(), fault.deleteKeys()
	winner := e.attachmentRow(results[0].Attachment.ID).ObjectKey
	if len(puts) != 2 || puts[0] == puts[1] || len(deletes) != 1 || deletes[0] == winner || !objectExists(t, fault.ObjectStorage, winner) || objectExists(t, fault.ObjectStorage, deletes[0]) {
		t.Fatalf("puts %v, deletes %v, referenced %s", puts, deletes, winner)
	}
}

// T-004-B403 (004/DD-11, ADR-036, INV-14): the answer of the COMMIT of a retirement is lost. The object is deleted only if the
// reread proves the retirement; a rollback or an unknown outcome never deletes the object of a file that may still be active, and
// the retirement can be sent again.
func TestRemoveAttachmentWithALostCommitAnswer(t *testing.T) {
	for _, fault := range []commitFault{commitConfirmed, commitRolledBack, commitUnknown} {
		t.Run(string(fault), func(t *testing.T) {
			e, store, logs, runner := newFaultEnv(t, fault)
			p, _ := e.base("Casa")
			file := e.mustUpload(p.ID, filefixture.PDF())
			key := e.attachmentRow(file.Attachment.ID).ObjectKey
			runner.arm()
			err := e.remove(e.co.Admin, p.ID, file.Attachment.ID)
			row := e.attachmentRow(file.Attachment.ID)
			switch fault {
			case commitConfirmed:
				if err != nil || row.RemovedAt == nil || row.ObjectDeletedAt == nil || objectExists(t, store.ObjectStorage, key) {
					t.Fatalf("a confirmed retirement: %v, %+v", err, row)
				}
			case commitRolledBack:
				if !errors.Is(err, errCommitLost) || row.RemovedAt != nil || len(store.deleteKeys()) != 0 || !objectExists(t, store.ObjectStorage, key) {
					t.Fatalf("a rolled back retirement: %v, %+v, deletes %v", err, row, store.deleteKeys())
				}
			case commitUnknown:
				if !errors.Is(err, project.ErrOutcomeUnknown) || len(store.deleteKeys()) != 0 || !objectExists(t, store.ObjectStorage, key) {
					t.Fatalf("an unknown outcome: %v, deletes %v", err, store.deleteKeys())
				}
			}
			if !strings.Contains(logs.String(), "event=project_commit_uncertain") || !strings.Contains(logs.String(), "outcome="+map[commitFault]string{
				commitConfirmed: "committed", commitRolledBack: "rolled_back", commitUnknown: "unknown"}[fault]) || strings.Contains(logs.String(), key) {
				t.Fatalf("the log of the uncertain commit: %s", logs.String())
			}
			// Sending it again finishes what is left in every case.
			runner.armed.Store(false)
			if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
				t.Fatalf("the retirement sent again: %v", err)
			}
			if row := e.attachmentRow(file.Attachment.ID); row.RemovedAt == nil || row.ObjectDeletedAt == nil || objectExists(t, store.ObjectStorage, key) {
				t.Fatalf("after sending it again: %+v", row)
			}
			if e.auditRowsOf("project.attachment_removed") != 1 {
				t.Fatalf("audit actions = %v", e.auditActions())
			}
		})
	}
}

// T-004-B403 (004/US-6.4, DD-11, NFR-004): when the Delete of the object fails after the retirement the answer is still a success,
// the file is already out of reach, the failure is a log event with ids and no key, and repeating the retirement retries it.
func TestRemoveAttachmentWhenTheDeleteFails(t *testing.T) {
	e, fault, logs := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	file := e.mustUpload(p.ID, filefixture.PDF())
	key := e.attachmentRow(file.Attachment.ID).ObjectKey
	fault.set(func(f *faultStorage) { f.deleteErr = fmt.Errorf("%w: boom", objectstore.ErrUnavailable) })
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatalf("a Delete that fails fails the retirement: %v", err)
	}
	if _, _, err := e.download(e.co.Admin, p.ID, file.Attachment.ID, ""); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("a retired file is still served: %v", err)
	}
	if active := e.list(e.co.Operator, p.ID, project.Paging{}, false); len(active.Items) != 0 {
		t.Fatalf("a retired file is still listed: %+v", active)
	}
	pending := e.list(e.co.Admin, p.ID, project.Paging{}, true)
	if len(pending.Items) != 1 || !pending.Items[0].CleanupPending || pending.Items[0].RemovedAt == nil {
		t.Fatalf("the administrator does not see the pending cleanup: %+v", pending)
	}
	if !strings.Contains(logs.String(), "event=attachment_cleanup_failed") || strings.Contains(logs.String(), key) || strings.Contains(logs.String(), "attachments/") {
		t.Fatalf("the log of the failed cleanup: %s", logs.String())
	}
	if !objectExists(t, fault.ObjectStorage, key) {
		t.Fatal("the object was deleted although the Delete failed")
	}
	fault.set(func(f *faultStorage) { f.deleteErr = nil })
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	if clean := e.list(e.co.Admin, p.ID, project.Paging{}, true); clean.Items[0].CleanupPending || objectExists(t, fault.ObjectStorage, key) {
		t.Fatalf("after the retry: %+v", clean)
	}
}

// T-004-B403 (004/DD-11, ADR-036): a file whose row is active and whose object is not in the store is an integrity failure: the
// answer is the recoverable unavailable one, never a not found of the project, and the log says so with ids only. If the file was
// retired between the failed read and the second look, the answer is a plain not found and no alert is raised.
func TestOpenAttachmentWithAMissingObject(t *testing.T) {
	e, fault, logs := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	file := e.mustUpload(p.ID, filefixture.PDF())
	key := e.attachmentRow(file.Attachment.ID).ObjectKey
	if err := fault.ObjectStorage.Delete(context.Background(), key); err != nil {
		t.Fatal(err)
	}
	integrity := integrityFailures(t)
	if _, _, err := e.download(e.co.Admin, p.ID, file.Attachment.ID, ""); !errors.Is(err, project.ErrObjectMissing) {
		t.Fatalf("a missing object of an active file = %v, want ErrObjectMissing", err)
	}
	// T-004-B602 (plan §12.1): the broken invariant is also counted, by kind.
	if got := integrityFailures(t) - integrity; got != 1 {
		t.Fatalf("project_integrity_failures_total[attachment_object_missing] grew by %d, want 1", got)
	}
	if fault.getCount() != 2 {
		t.Fatalf("the store was read %d times: one retry after looking at the reference again", fault.getCount())
	}
	if !strings.Contains(logs.String(), "event=attachment_object_missing") || strings.Contains(logs.String(), key) || strings.Contains(logs.String(), "attachments/") ||
		!strings.Contains(logs.String(), file.Attachment.ID.String()) {
		t.Fatalf("the integrity alert: %s", logs.String())
	}
	if _, err := e.svc.Get(context.Background(), e.co.Admin, p.ID); err != nil {
		t.Fatalf("the project is not readable: %v", err)
	}

	// The retirement wins the race against a download: the object disappears after the reference was read.
	second := e.mustUpload(p.ID, filefixture.PDF())
	fault.set(func(f *faultStorage) {
		f.beforeGet = func(ctx context.Context, _ string) {
			f.beforeGet = nil
			if err := e.remove(e.co.Admin, p.ID, second.Attachment.ID); err != nil {
				t.Errorf("retiring during the download: %v", err)
			}
		}
	})
	logs.mu.Lock()
	logs.buf.Reset()
	logs.mu.Unlock()
	if _, _, err := e.download(e.co.Admin, p.ID, second.Attachment.ID, ""); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("a file retired during the download = %v, want ErrNotFound", err)
	}
	if strings.Contains(logs.String(), "attachment_object_missing") || integrityFailures(t) != integrity+1 {
		t.Fatalf("an alert for a file that was retired: %s", logs.String())
	}
}

// integrityFailures reads the counter of active files whose object is missing (plan §12.1).
func integrityFailures(t *testing.T) int64 {
	t.Helper()
	m, ok := expvar.Get("project_integrity_failures_total").(*expvar.Map)
	if !ok {
		t.Fatal("project_integrity_failures_total is not published as a map of counters")
	}
	v, ok := m.Get("attachment_object_missing").(*expvar.Int)
	if !ok {
		return 0
	}
	return v.Value()
}

// T-004-B403 (004/DD-10, ADR-036): a transfer that began before the retirement may finish; every request after it is not found.
func TestOpenAttachmentTransferInFlightSurvivesTheRetirement(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	data := filefixture.Pad(filefixture.PDF(), 2*1024*1024)
	file := e.mustUpload(p.ID, data)
	gate, started := make(chan struct{}), make(chan struct{})
	fault.set(func(f *faultStorage) {
		f.wrapGet = func(r io.ReadCloser) io.ReadCloser {
			return &gatedReader{ReadCloser: r, first: 1024, gate: gate, started: started}
		}
	})
	content, err := e.svc.OpenAttachment(context.Background(), e.co.Admin, p.ID, file.Attachment.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	received := make(chan []byte, 1)
	go func() {
		defer content.Body.Close()
		got, _ := io.ReadAll(content.Body)
		received <- got
	}()
	select {
	case <-started:
	case <-time.After(20 * time.Second):
		t.Fatal("the transfer did not start")
	}
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.download(e.co.Admin, p.ID, file.Attachment.ID, ""); !errors.Is(err, project.ErrNotFound) {
		t.Fatalf("a request after the retirement = %v, want ErrNotFound", err)
	}
	close(gate)
	if got := <-received; !bytes.Equal(got, data) {
		t.Fatalf("the transfer in flight received %d of %d bytes", len(got), len(data))
	}
}

func filefixtureDigest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
