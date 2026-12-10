//go:build integration

package project_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/testsupport/filefixture"
	"github.com/google/uuid"
)

// T-004-B401 (004/US-6.4, P-5, DD-10, ADR-036): the author and the administrator retire a file; another operator may not. The
// retirement is audited with the project id only, leaves the revision of the project alone, deletes the object after the
// commit and records that it was deleted. A closed and an archived project allow it.
func TestRemoveAttachmentByAuthorOrAdministrator(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	otherOperator := e.co.Operator
	otherOperator.UserID = uuid.New()
	p, _ := e.base("Casa")
	byAdmin := e.mustUpload(p.ID, filefixture.PNG(t, 4, 4)) // uploaded by the administrator; the next one is the operator's
	own, err := e.uploadAs(e.co.Operator, p.ID, uuid.New(), filefixture.PDF())
	if err != nil {
		t.Fatal(err)
	}
	third := e.mustUpload(p.ID, filefixture.PDF())
	revision := e.revisionOf(p.ID)

	// Another operator (a user of the company that is not the author) is refused and nothing changes.
	e.exec(`INSERT INTO app.users (id, tenant_id, email, name, password_hash, role, status) VALUES ($1, $2, 'otro@example.test', 'Otro', '$argon2id$fixture', 'operator', 'active')`,
		otherOperator.UserID, e.co.ID)
	if err := e.remove(otherOperator, p.ID, own.Attachment.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("another operator = %v, want ErrForbidden", err)
	}
	if row := e.attachmentRow(own.Attachment.ID); row.RemovedAt != nil || len(fault.deleteKeys()) != 0 {
		t.Fatalf("a refused retirement changed the file: %+v, deletes %v", row, fault.deleteKeys())
	}
	if err := e.remove(e.co.Operator, p.ID, byAdmin.Attachment.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("an operator retiring the file of the administrator = %v, want ErrForbidden", err)
	}

	// The author retires their own file; the administrator retires one of anybody.
	if err := e.remove(e.co.Operator, p.ID, own.Attachment.ID); err != nil {
		t.Fatalf("the author: %v", err)
	}
	if err := e.remove(e.co.Admin, p.ID, byAdmin.Attachment.ID); err != nil {
		t.Fatalf("the administrator: %v", err)
	}
	ownRow, otherRow := e.attachmentRow(own.Attachment.ID), e.attachmentRow(byAdmin.Attachment.ID)
	if ownRow.RemovedAt == nil || ownRow.RemovedBy == nil || *ownRow.RemovedBy != e.co.Operator.UserID || ownRow.ObjectDeletedAt == nil ||
		ownRow.ObjectDeletedAt.Before(*ownRow.RemovedAt) {
		t.Fatalf("the retired file of the operator = %+v", ownRow)
	}
	if otherRow.RemovedBy == nil || *otherRow.RemovedBy != e.co.Admin.UserID || otherRow.ObjectDeletedAt == nil {
		t.Fatalf("the retired file removed by the administrator = %+v", otherRow)
	}
	for _, key := range []string{ownRow.ObjectKey, otherRow.ObjectKey} {
		if objectExists(t, fault.ObjectStorage, key) {
			t.Errorf("the object of a retired file is still in the store")
		}
	}
	if !objectExists(t, fault.ObjectStorage, e.attachmentRow(third.Attachment.ID).ObjectKey) {
		t.Fatal("the object of a file that is not retired was deleted")
	}
	if e.revisionOf(p.ID) != revision {
		t.Fatalf("retiring a file moved the revision from %d to %d", revision, e.revisionOf(p.ID))
	}
	if e.auditRowsOf("project.attachment_removed") != 2 {
		t.Fatalf("audit actions = %v", e.auditActions())
	}
	var data, targetType string
	var target uuid.UUID
	err = testRunner(t).InTenantTx(context.Background(), e.co.ID, func(ctx context.Context, tx db.Tx) error {
		return tx.QueryRow(ctx, `SELECT data::text, target_type, target_id FROM app.audit_log WHERE action = 'project.attachment_removed' AND target_id = $1`, own.Attachment.ID).
			Scan(&data, &targetType, &target)
	})
	if err != nil || targetType != "attachment" || data != `{"project_id": "`+p.ID.String()+`"}` {
		t.Fatalf("audit of the retirement: %s data %s, %v", targetType, data, err)
	}
	for _, secret := range []string{ownRow.ObjectKey, ownRow.SHA256, "attachments/"} {
		if n := e.auditRowsWith(secret); n != 0 {
			t.Errorf("%d rows of the audit carry %q", n, secret)
		}
	}

	// A closed project and an archived one allow the retirement.
	e.mustMove(p.ID, e.revisionOf(p.ID), e.stageID("Finalizado"))
	closed := e.mustUpload(p.ID, filefixture.PDF())
	if err := e.remove(e.co.Admin, p.ID, closed.Attachment.ID); err != nil {
		t.Fatalf("closed project: %v", err)
	}
	e.archive(p.ID)
	if err := e.remove(e.co.Admin, p.ID, third.Attachment.ID); err != nil {
		t.Fatalf("archived project: %v", err)
	}
	if e.auditRowsOf("project.attachment_removed") != 4 {
		t.Fatalf("audit actions = %v", e.auditActions())
	}
}

// T-004-B401 (004/US-6.4, FR-012, DD-13): a file of another project, of another company or that does not exist is the same not
// found, and the permission of a refused user is decided before the file is looked at.
func TestRemoveAttachmentScope(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	other, _ := e.base("Otra")
	file := e.mustUpload(p.ID, filefixture.PDF())
	foreign := e.sibling()
	for name, try := range map[string]func() error{
		"another project of the company": func() error { return e.remove(e.co.Admin, other.ID, file.Attachment.ID) },
		"another company":                func() error { return foreign.remove(foreign.co.Admin, p.ID, file.Attachment.ID) },
		"a file that does not exist":     func() error { return e.remove(e.co.Admin, p.ID, uuid.New()) },
		"a project that does not exist":  func() error { return e.remove(e.co.Admin, uuid.New(), file.Attachment.ID) },
	} {
		if err := try(); !errors.Is(err, project.ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", name, err)
		}
	}
	if e.attachmentRow(file.Attachment.ID).RemovedAt != nil || len(fault.deleteKeys()) != 0 {
		t.Fatal("a retirement out of scope changed the file")
	}
}

// T-004-B401 (004/US-6.4, DD-4): two retirements of the same file at once leave one author, one instant and one audit row; the
// second one is the 204 that retries the cleanup, and the object ends up deleted.
func TestRemoveAttachmentConcurrently(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	file := e.mustUpload(p.ID, filefixture.PDF())
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = e.remove(e.co.Admin, p.ID, file.Attachment.ID)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatalf("a concurrent retirement failed: %v", err)
		}
	}
	row := e.attachmentRow(file.Attachment.ID)
	if row.RemovedAt == nil || row.ObjectDeletedAt == nil || e.auditRowsOf("project.attachment_removed") != 1 || objectExists(t, fault.ObjectStorage, row.ObjectKey) {
		t.Fatalf("row %+v, audits %d", row, e.auditRowsOf("project.attachment_removed"))
	}
}

// T-004-B404 (004/US-6.4, DD-11, ADR-036): the Delete of the object is retried by repeating the retirement: it never changes who
// retired the file nor when, it audits nothing, and once the store confirmed it, it does not call the store again.
func TestRemoveAttachmentRepeatedRetriesOnlyThePendingCleanup(t *testing.T) {
	e, fault, _ := newAttachmentEnv(t)
	p, _ := e.base("Casa")
	file := e.mustUpload(p.ID, filefixture.PDF())
	fault.set(func(f *faultStorage) { f.deleteErr = errors.New("store is down") })
	if err := e.remove(e.co.Operator, p.ID, file.Attachment.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("the operator is not the author: %v", err)
	}
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatalf("the Delete that fails does not fail the retirement: %v", err)
	}
	pending := e.attachmentRow(file.Attachment.ID)
	if pending.RemovedAt == nil || pending.ObjectDeletedAt != nil {
		t.Fatalf("row = %+v, want retired with the cleanup pending", pending)
	}
	fault.set(func(f *faultStorage) { f.deleteErr = nil })
	e.advance()
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	done := e.attachmentRow(file.Attachment.ID)
	if done.ObjectDeletedAt == nil || !done.RemovedAt.Equal(*pending.RemovedAt) || *done.RemovedBy != *pending.RemovedBy || objectExists(t, fault.ObjectStorage, done.ObjectKey) {
		t.Fatalf("after the retry = %+v (was %+v)", done, pending)
	}
	deletes := len(fault.deleteKeys())
	e.advance()
	if err := e.remove(e.co.Admin, p.ID, file.Attachment.ID); err != nil {
		t.Fatal(err)
	}
	if len(fault.deleteKeys()) != deletes || e.auditRowsOf("project.attachment_removed") != 1 || !e.attachmentRow(file.Attachment.ID).ObjectDeletedAt.Equal(*done.ObjectDeletedAt) {
		t.Fatalf("a third retirement called the store again (%d deletes) or audited", len(fault.deleteKeys()))
	}
	// An operator that is not the author cannot use the retry either.
	if err := e.remove(e.co.Operator, p.ID, file.Attachment.ID); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("retry by another operator = %v", err)
	}
}
