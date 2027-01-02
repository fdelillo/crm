package quote

import (
	"context"
	"errors"
	"expvar"
	"fmt"
	"io"
	"log/slog"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/quote/store"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// downloadsTotal counts the downloads with closed keys, "<private|public>/<outcome>", and nothing that names a link, a quote or a company
// (005/plan §12.1).
var downloadsTotal = expvar.NewMap("quote_document_download_total")

// StoredPDF is an emitted document being read from the store. Body is the caller's to close. The name has no personal data.
type StoredPDF struct {
	Body     io.ReadCloser
	Size     int64
	FileName string
}

// DownloadPDF opens the PDF a quote was sent with, for both roles and whatever happened to the quote, its link or its project since. A
// draft has none: ErrNotFound. It is always the same copy: an object that is missing is a failure of integrity and is never rendered again.
// T-005-B502 (005/US-3.8, FR-005, FR-017, INV-5)
func (s *Service) DownloadPDF(ctx context.Context, p authz.Principal, id uuid.UUID) (StoredPDF, error) {
	if !canManage(p) {
		return StoredPDF{}, authz.ErrForbidden
	}
	var key string
	var size, number int64
	err := s.d.Runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		q := store.New(tx)
		row, err := q.GetQuote(ctx, store.GetQuoteParams{TenantID: p.TenantID, ID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get quote: %w", db.MapError(err))
		}
		object, err := q.GetQuoteDocumentObject(ctx, store.GetQuoteDocumentObjectParams{TenantID: p.TenantID, QuoteID: id})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get document: %w", db.MapError(err))
		}
		key, size, number = object.ObjectKey, object.ByteSize, row.Number
		return nil
	})
	if err != nil {
		return StoredPDF{}, err
	}
	return s.openDocument(ctx, "private", key, size, number, slog.String("tenant_id", p.TenantID.String()), slog.String("quote_id", id.String()))
}

// DownloadPublicPDF opens the PDF of a verified link, with no session: the signature says the company, and the row of the link says whether
// it is still open. ErrNotFound is the one answer for a link that does not exist, that was revoked or whose quote was discarded, cancelled
// or invalidated. An expired quote and an archived project close nothing (P-2). The transaction ends before the store is read, so a
// download that was authorized before a revocation can finish.
// T-005-B502 (005/US-3.3, US-3.7, FR-014, DD-7, ADR-039, INV-15)
func (s *Service) DownloadPublicPDF(ctx context.Context, link PublicLink) (StoredPDF, error) {
	if link.linkID == uuid.Nil {
		return StoredPDF{}, ErrNotFound // the zero value was verified by nobody
	}
	var row store.GetPublicQuoteDocumentRow
	err := s.d.Runner.InTenantTx(ctx, link.tenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		row, err = store.New(tx).GetPublicQuoteDocument(ctx, store.GetPublicQuoteDocumentParams{TenantID: link.tenantID, ID: link.linkID})
		if err != nil {
			if isNotFound(err) {
				return ErrNotFound
			}
			return fmt.Errorf("quote: get public document: %w", db.MapError(err))
		}
		return nil
	})
	if isMissingCompany(err) {
		err = ErrNotFound
	}
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			downloadsTotal.Add("public/not_found", 1)
		}
		return StoredPDF{}, err
	}
	return s.openDocument(ctx, "public", row.ObjectKey, row.ByteSize, row.Number)
}

// isMissingCompany recognizes a company whose role does not exist (22023 for SET ROLE in PostgreSQL 18): a link signed for a database
// that is not this one any more.
func isMissingCompany(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22023"
}

// openDocument opens the object of a document that is referenced. ids go to the log of a failure, only for a caller with a session; the
// key and the cause never do (005/plan §12.1).
func (s *Service) openDocument(ctx context.Context, access, key string, size, number int64, ids ...slog.Attr) (StoredPDF, error) {
	body, info, err := s.d.Storage.Get(ctx, key)
	if err == nil && info.Size != size {
		_ = body.Close()
		err = objectstore.ErrNotFound // these are not the bytes that were emitted
	}
	switch {
	case err == nil:
		downloadsTotal.Add(access+"/ok", 1)
		return StoredPDF{Body: body, Size: size, FileName: FormatNumber(number) + ".pdf"}, nil
	case ctx.Err() != nil:
		return StoredPDF{}, err
	case errors.Is(err, objectstore.ErrNotFound):
		downloadsTotal.Add(access+"/missing", 1)
		integrityFailures.Add("document_missing", 1)
		s.d.Logger.LogAttrs(ctx, slog.LevelError, "the object of an emitted quote is missing", append([]slog.Attr{slog.String("event", "quote_document_missing"),
			slog.String("access", access), slog.String("request_id", httpx.RequestIDFrom(ctx))}, ids...)...)
	default:
		downloadsTotal.Add(access+"/unavailable", 1)
	}
	return StoredPDF{}, fmt.Errorf("%w: the document cannot be read: %w", ErrProviderFailed, err)
}
