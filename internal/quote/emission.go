package quote

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/project"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// NewEmission is the command that sends a draft. The document depends on the project too (its customer and its currency), so its revision
// is expected as well (005/contract).
type NewEmission struct {
	RequestID               uuid.UUID
	ExpectedRevision        int64
	ExpectedProjectRevision int64
}

func normalizeEmission(in NewEmission) FieldErrors {
	fields := FieldErrors{}
	if in.RequestID == uuid.Nil {
		fields["request_id"] = "required"
	}
	if !validRevision(in.ExpectedRevision) {
		fields["expected_revision"] = "invalid_value"
	}
	if !validRevision(in.ExpectedProjectRevision) {
		fields["expected_project_revision"] = "invalid_value"
	}
	if len(fields) == 0 {
		return nil
	}
	return fields
}

func emissionFingerprint(p authz.Principal, quoteID uuid.UUID, in NewEmission) []byte {
	return fingerprint(p.TenantID, p.UserID, CommandSend, in.RequestID, quoteID.String(), strconv.FormatInt(in.ExpectedRevision, 10),
		strconv.FormatInt(in.ExpectedProjectRevision, 10))
}

// candidate is the document one attempt prepared and put in the store. It is nothing until the transaction of the emission names it.
type candidate struct {
	documentID uuid.UUID
	objectKey  string
	snapshot   DocumentSnapshot
	encoded    []byte
	pdf        RenderedPDF
	digest     [sha256.Size]byte
	zone       *time.Location
	sentAt     time.Time
}

// documentKey is the key of the object of an attempt: private, per company and quote, with an id of its own. It is never reused, so an
// attempt cannot overwrite the document of another one.
func documentKey(tenantID, quoteID, documentID uuid.UUID) string {
	return "tenants/" + tenantID.String() + "/quotes/" + quoteID.String() + "/" + documentID.String() + ".pdf"
}

// Send emits a draft: it freezes what it says in an immutable PDF with its public link, and from then on the customer of the project is
// fixed. It sends no message and proves no delivery. There is no transaction across the database and the store, so the order is the one of
// ADR-036 (005/plan §4.3):
//
//  1. a short transaction looks for the receipt of the request before anything else: a repeated request is answered with it, whatever
//     happened to the quote, its project or its company since, and with nothing read from the logo, the renderer or the store. A new one
//     that is known to be refused is refused here, with no object left behind;
//  2. with no connection held, the company and its logo are read, the PDF is rendered and it is put under a key of this attempt;
//  3. the transaction of the emission locks the customer, the project and the quote, looks for the receipt again (another attempt may have
//     won) and only then checks the customer, the project, both revisions, the identity the document names and that it is still the day it
//     says. The document, the link, the status, the receipt and the audit are one confirmation;
//  4. the object of an attempt that is proved not to be referenced is deleted. If the COMMIT itself fails nothing is assumed: see
//     reconcile. An outcome nobody can tell keeps the object and the request.
//
// The revision of the project does not move: nothing of its row changes.
// T-005-B502 (005/US-3.2, US-3.4, US-3.6, FR-005, FR-006, P-2, DD-2, DD-6, ADR-036, ADR-038, INV-5, INV-6, INV-8, INV-18)
func (s *Service) Send(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewEmission, meta RequestMeta) (Result, error) {
	if !canManage(p) {
		return Result{}, authz.ErrForbidden
	}
	if fields := normalizeEmission(in); fields != nil {
		return Result{}, s.RejectInvalidCommand(ctx, p, quoteID, in.RequestID, fields)
	}
	fp := emissionFingerprint(p, quoteID, in)
	draft, replayed, err := s.draftToSend(ctx, p, quoteID, in, fp)
	if err != nil {
		return Result{}, err
	}
	if replayed != nil {
		return *replayed, nil
	}
	c, err := s.prepareDocument(ctx, p, quoteID, draft)
	if err != nil {
		return Result{}, err
	}
	out, completed, err := s.publish(ctx, p, quoteID, draft, c, in, fp, meta)
	answered := err == nil
	if err != nil && completed {
		out, err = s.reconcile(ctx, p, draft.project.ID, in.RequestID, fp, err)
		if errors.Is(err, ErrOutcomeUnknown) {
			documentsTotal.Add("send/uncertain", 1)
			return Result{}, err // the document may be the one of the quote: its object stays, private
		}
	}
	switch {
	case err != nil:
		s.deleteCandidate(ctx, p, quoteID, c.objectKey, "compensation")
		return Result{}, err
	case out.Receipt.DocumentID == nil || *out.Receipt.DocumentID != c.documentID:
		s.deleteCandidate(ctx, p, quoteID, c.objectKey, "surplus") // another attempt of the same request is the one that was confirmed
	default:
		documentsTotal.Add("send/ok", 1)
		if answered { // a COMMIT whose answer was lost has its own events
			s.commandCommitted(ctx, p, out.Receipt)
		}
	}
	return out, nil
}

// draftToSend is the first transaction of an emission: the receipt of a request that already happened, or what its document will say.
func (s *Service) draftToSend(ctx context.Context, p authz.Principal, quoteID uuid.UUID, in NewEmission, fp []byte) (draftDocument, *Result, error) {
	var draft draftDocument
	var replayed *Result
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		row, err := store.New(tx).GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		res, found, err := s.replay(ctx, tx, p, in.RequestID, fp)
		if err != nil {
			return err
		}
		if found {
			replayed = &res
			return nil
		}
		if draft, err = s.draftDocumentInTx(ctx, tx, p, row, in.ExpectedRevision, in.ExpectedProjectRevision); err != nil {
			return err
		}
		customer, err := s.d.Customers.LockCustomerForQuoteInTx(ctx, tx, p.TenantID, draft.project.CustomerID)
		if err != nil {
			return fmt.Errorf("quote: customer of the quote: %w", integrityOf(err))
		}
		if !customer.Active {
			return ErrInvalidState
		}
		return nil
	})
	return draft, replayed, err
}

// prepareDocument renders the PDF and puts it in the store, with no transaction open.
func (s *Service) prepareDocument(ctx context.Context, p authz.Principal, quoteID uuid.UUID, draft draftDocument) (candidate, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return candidate{}, fmt.Errorf("quote: new document id: %w", err)
	}
	c := candidate{documentID: id, objectKey: documentKey(p.TenantID, quoteID, id), snapshot: draft.snapshot, sentAt: storedInstant(s.d.Clock.Now())}
	c.pdf, c.zone, err = s.renderDocument(ctx, p, "send", &c.snapshot, draft.validityDays, c.sentAt)
	if err != nil {
		return candidate{}, err
	}
	c.digest = sha256.Sum256(c.pdf.Data)
	if c.encoded, err = encodeSnapshot(c.snapshot); err != nil {
		return candidate{}, err
	}
	if err := s.d.Storage.Put(ctx, c.objectKey, bytes.NewReader(c.pdf.Data), int64(len(c.pdf.Data)), "application/pdf"); err != nil {
		return candidate{}, s.documentFailed(ctx, "send", "put", fmt.Errorf("%w: put document: %w", ErrProviderFailed, err))
	}
	return c, nil
}

// publish is the transaction of the emission. completed says that its function ran to the end, so an error is the one of the COMMIT; with
// false the rollback is certain.
func (s *Service) publish(ctx context.Context, p authz.Principal, quoteID uuid.UUID, draft draftDocument, c candidate, in NewEmission, fp []byte,
	meta RequestMeta) (out Result, completed bool, err error) {
	err = s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		customer, err := s.d.Customers.LockCustomerForQuoteInTx(ctx, tx, p.TenantID, draft.project.CustomerID)
		if err != nil {
			return fmt.Errorf("quote: lock customer: %w", integrityOf(err))
		}
		ref, err := s.d.Projects.LockCommercialProjectInTx(ctx, tx, p, draft.project.ID)
		if err != nil {
			return projectError(err)
		}
		q := store.New(tx)
		row, err := q.LockQuote(ctx, store.LockQuoteParams{TenantID: p.TenantID, ID: quoteID})
		if err != nil {
			return fmt.Errorf("quote: lock quote: %w", db.MapError(err))
		}
		// Another attempt of the same request may have committed while this one was writing its PDF, and the customer or the project may have
		// been archived since: its receipt is the answer before any of that is looked at.
		if res, found, err := s.replay(ctx, tx, p, in.RequestID, fp); err != nil || found {
			out, completed = res, found
			return err
		}
		now := storedInstant(s.d.Clock.Now())
		if !customer.Active || ref.Archived || ref.Revision != in.ExpectedProjectRevision || ref.CustomerID != c.snapshot.CustomerID ||
			ref.Currency != c.snapshot.Currency || row.StoredStatus != string(StatusDraft) || row.Revision != in.ExpectedRevision ||
			now.In(c.zone).Format(dateLayout) != c.snapshot.IssuedOn.Format(dateLayout) {
			return ErrInvalidState
		}
		if _, err := q.InsertQuoteDocument(ctx, store.InsertQuoteDocumentParams{ID: c.documentID, TenantID: p.TenantID, QuoteID: row.ID, QuoteRevision: row.Revision,
			CustomerID: c.snapshot.CustomerID, Currency: c.snapshot.Currency, SnapshotVersion: snapshotVersion, Snapshot: c.encoded,
			TotalCents: c.snapshot.Totals.Total.AmountCents, ObjectKey: c.objectKey, ByteSize: int64(len(c.pdf.Data)), PageCount: int32(c.pdf.Pages),
			ContentDigest: c.digest[:], IssuedOn: dateColumn(c.snapshot.IssuedOn), ValidUntil: dateColumn(c.snapshot.ValidUntil),
			DocumentTimezone: c.zone.String(), SentAt: c.sentAt, SentBy: p.UserID}); err != nil {
			return fmt.Errorf("quote: insert document: %w", db.MapError(err))
		}
		if _, err := q.InsertQuoteLink(ctx, store.InsertQuoteLinkParams{TenantID: p.TenantID, DocumentID: c.documentID, KeyVersion: s.d.Links.current(),
			CreatedBy: p.UserID, Now: now}); err != nil {
			return fmt.Errorf("quote: insert link: %w", db.MapError(err))
		}
		sent, err := q.MarkQuoteSent(ctx, store.MarkQuoteSentParams{ActorUserID: p.UserID, Now: now, TenantID: p.TenantID, ID: row.ID})
		if err != nil {
			return fmt.Errorf("quote: mark sent: %w", db.MapError(err))
		}
		cmd, err := insertReceipt(ctx, q, store.InsertQuoteCommandParams{TenantID: p.TenantID, RequestID: in.RequestID, ActorUserID: p.UserID,
			CommandKind: string(CommandSend), QuoteID: row.ID, ProjectID: row.ProjectID, FingerprintVersion: fingerprintVersion, Fingerprint: fp,
			ResultQuoteRevision: sent.Revision, ResultProjectRevision: ref.Revision, ResultStatus: string(StatusSent), DocumentID: nullUUID(&c.documentID), Now: now})
		if err != nil {
			return err
		}
		// Ids and the revision: never an amount, a name, the key of the object, its digest, the link nor its signature (data-model §7).
		if err := s.d.Audit.Record(ctx, tx, audit.Entry{TenantID: p.TenantID, ActorUserID: &p.UserID, Action: "quote.sent", TargetType: "quote",
			TargetID: &row.ID, Data: map[string]any{"command_id": in.RequestID.String(), "project_id": row.ProjectID.String(), "revision": sent.Revision,
				"document_id": c.documentID.String()}, IP: meta.IP, UserAgent: meta.UserAgent}); err != nil {
			return fmt.Errorf("quote: audit sent: %w", err)
		}
		result, err := s.readQuote(ctx, tx, p, sent)
		if err != nil {
			return err
		}
		out = Result{Quote: result, Receipt: receiptOf(cmd), Warnings: warningsOf(cmd)}
		completed = true
		return nil
	})
	return out, completed, err
}

// deleteCandidate deletes the object of an attempt that is proved not to be referenced. It survives a request that is gone and is bounded;
// a failure leaves a private orphan, which is accepted and logged with ids and never with the key (005/plan §4.3).
func (s *Service) deleteCandidate(ctx context.Context, p authz.Principal, quoteID uuid.UUID, key, phase string) {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), reconcileTimeout)
	defer cancel()
	documentsTotal.Add("send/"+phase, 1)
	if err := s.d.Storage.Delete(cleanup, key); err != nil {
		reason := "error"
		if errors.Is(err, objectstore.ErrUnavailable) {
			reason = "unavailable"
		}
		s.d.Logger.LogAttrs(cleanup, slog.LevelWarn, "quote document cleanup failed", slog.String("event", "quote_document_cleanup_failed"),
			slog.String("phase", phase), slog.String("reason", reason), slog.String("tenant_id", p.TenantID.String()), slog.String("quote_id", quoteID.String()),
			slog.String("request_id", httpx.RequestIDFrom(ctx)))
	}
}

func dateColumn(day time.Time) pgtype.Date { return pgtype.Date{Time: day, Valid: true} }

// draftDocument is what the document of a draft says, except for the company and the dates, with the project it was read from.
type draftDocument struct {
	snapshot     DocumentSnapshot
	validityDays int
	project      project.CommercialReference
}
