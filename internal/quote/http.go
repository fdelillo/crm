package quote

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	maxListLimit  = 100
	maxListOffset = 1000000
)

// RegisterRoutes expects Authenticate outside the group it receives. Every route sits behind RequirePermission, so the
// permissions are decided before the body is read or the quote is looked up (001/INV-12, 005/DD-8).
//
// It is every operation of the contract but the public download, which has no session: see RegisterPublicRoutes. The approval and its void
// answer with their guards (409 while their providers are not real).
// T-005-B104, T-005-B106 (005/FR-001, FR-008, FR-017, DD-1, DD-8, DD-12, ADR-041, INV-9, INV-10), T-005-B204 (005/FR-012, DD-2),
// T-005-B302 (005/FR-009, FR-015, DD-6), T-005-B404 (005/FR-005), T-005-B502, T-005-B506 (005/FR-006, FR-014, DD-7)
func RegisterRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.QuotesManage), authz.RequirePermission(authz.ProjectsManage))
		r.Get("/api/v1/projects/{projectId}/quotes", func(w http.ResponseWriter, req *http.Request) {
			projectID, ok := idParam(w, req, "projectId")
			if !ok {
				return
			}
			filter, ok := listFilterFrom(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.List(req.Context(), p, projectID, filter)
			if writeError(w, req, err, logger) {
				return
			}
			items := make([]quoteJSON, len(page.Items))
			for i, q := range page.Items {
				items[i] = quoteJSONOf(q)
			}
			writeJSON(w, http.StatusOK, listJSON{Items: items, HasMore: page.HasMore})
		})
		r.Post("/api/v1/projects/{projectId}/quotes", func(w http.ResponseWriter, req *http.Request) {
			projectID, ok := idParam(w, req, "projectId")
			if !ok {
				return
			}
			var body createRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			in, fields := body.toNewQuote(projectID)
			if fields != nil {
				_, more := normalizeNewQuote(in)
				writeError(w, req, service.RejectInvalidCreate(req.Context(), p, projectID, in.RequestID, fields.with(more)), logger)
				return
			}
			res, err := service.Create(req.Context(), p, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusCreated, resultJSONOf(res))
		})
		r.Get("/api/v1/quotes/{quoteId}", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			q, err := service.Get(req.Context(), p, id)
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, quoteJSONOf(q))
		})
		r.Put("/api/v1/quotes/{quoteId}", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			var body replaceRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			in, fields := body.toReplacement()
			if fields != nil {
				_, more := normalizeReplacement(in)
				writeError(w, req, service.RejectInvalidCommand(req.Context(), p, id, in.RequestID, fields.with(more)), logger)
				return
			}
			res, err := service.Replace(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, resultJSONOf(res))
		})
		r.Post("/api/v1/quotes/{quoteId}/duplicate", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			var body copyRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			in, fields := body.toNewCopy()
			if fields != nil {
				_, more := normalizeCopy(in)
				writeError(w, req, service.RejectInvalidCommand(req.Context(), p, id, in.RequestID, fields.with(more)), logger)
				return
			}
			res, err := service.Duplicate(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusCreated, resultJSONOf(res))
		})
		r.Post("/api/v1/quotes/{quoteId}/discard", func(w http.ResponseWriter, req *http.Request) {
			var body discardRequest
			retireQuote(w, req, &body, service, service.Discard, discardRule, logger)
		})
		r.With(authz.RequirePermission(authz.QuotesCancel)).Post("/api/v1/quotes/{quoteId}/cancel", func(w http.ResponseWriter, req *http.Request) {
			var body cancelRequest
			retireQuote(w, req, &body, service, service.Cancel, cancelRule, logger)
		})
		// The preview saves nothing, so it has no request id. Its answer is the PDF itself: never cached, indexed or opened in place.
		r.Post("/api/v1/quotes/{quoteId}/preview", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			var body revisionRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			if !body.ExpectedRevision.present {
				writeError(w, req, service.RejectInvalidCommand(req.Context(), p, id, uuid.Nil, FieldErrors{"expected_revision": "required"}), logger)
				return
			}
			preview, err := service.Preview(req.Context(), p, id, body.ExpectedRevision.value)
			if writeError(w, req, err, logger) {
				return
			}
			setPDFHeaders(w, int64(len(preview.PDF.Data)), preview.FileName)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(preview.PDF.Data)
		})
		r.Post("/api/v1/quotes/{quoteId}/send", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			var body sendRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			in, fields := body.toNewEmission()
			if fields != nil {
				writeError(w, req, service.RejectInvalidCommand(req.Context(), p, id, in.RequestID, fields.with(normalizeEmission(in))), logger)
				return
			}
			res, err := service.Send(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, resultJSONOf(res))
		})
		r.Get("/api/v1/quotes/{quoteId}/pdf", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			pdf, err := service.DownloadPDF(req.Context(), p, id)
			if writeError(w, req, err, logger) {
				return
			}
			streamPDF(w, req, pdf, "private", logger)
		})
		r.Get("/api/v1/quotes/{quoteId}/share", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			share, err := service.Share(req.Context(), p, id)
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, shareJSON(share))
		})
		r.With(authz.RequirePermission(authz.QuotesLinksRevoke)).Post("/api/v1/quotes/{quoteId}/revoke-link", func(w http.ResponseWriter, req *http.Request) {
			var body cancelRequest // the same QuoteReasonRequest of the contract
			retireQuote(w, req, &body, service, service.RevokeLink, revokeRule, logger)
		})
		// The approval and its void answer what their guard says: 403 by permission before anything is looked up, 404 for a
		// quote that is not the company's and 409 because the capability is not there. The body is not read: no command of
		// them can run in this phase, so nothing of it is validated or kept (005/DD-1, INV-10).
		r.With(authz.RequirePermission(authz.QuotesApprove)).Post("/api/v1/quotes/{quoteId}/approve", func(w http.ResponseWriter, req *http.Request) {
			id, ok := idParam(w, req, "quoteId")
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			writeError(w, req, service.Approve(req.Context(), p, id), logger)
		})
		r.With(authz.RequirePermission(authz.QuotesApprove), authz.RequirePermission(authz.MovementsVoid)).
			Post("/api/v1/quotes/{quoteId}/void-approval", func(w http.ResponseWriter, req *http.Request) {
				id, ok := idParam(w, req, "quoteId")
				if !ok {
					return
				}
				p, _ := authz.PrincipalFrom(req.Context())
				writeError(w, req, service.VoidApproval(req.Context(), p, id), logger)
			})
	})
}

// retirementRequest is the body of a discard or of a cancellation: they differ in whether the reason may be absent or null.
type retirementRequest interface {
	toNewRetirement() (NewRetirement, FieldErrors)
}

// retireQuote is the handler both retirements and the revocation of a link share.
func retireQuote(w http.ResponseWriter, req *http.Request, body retirementRequest, service *Service,
	command func(context.Context, authz.Principal, uuid.UUID, NewRetirement, RequestMeta) (Result, error), rule retirementRule, logger *slog.Logger) {
	id, ok := idParam(w, req, "quoteId")
	if !ok {
		return
	}
	if err := httpx.DecodeJSON(w, req, body); err != nil {
		return
	}
	p, _ := authz.PrincipalFrom(req.Context())
	in, fields := body.toNewRetirement()
	if fields != nil {
		_, more := normalizeRetirement(in, rule)
		writeError(w, req, service.RejectInvalidCommand(req.Context(), p, id, in.RequestID, fields.with(more)), logger)
		return
	}
	res, err := command(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
	if writeError(w, req, err, logger) {
		return
	}
	writeJSON(w, http.StatusOK, resultJSONOf(res))
}

// with adds the fields the rules of the command found to the ones the body itself lacks, so the form marks them all at once. What the
// body says of a field wins.
func (f FieldErrors) with(more FieldErrors) FieldErrors {
	for name, code := range more {
		if _, taken := f[name]; !taken {
			f[name] = code
		}
	}
	return f
}

// idParam reads a UUID of the path: a malformed one is the same 404 as one of another company (005/plan §8.1).
func idParam(w http.ResponseWriter, req *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(req, name))
	if err != nil {
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
		return uuid.Nil, false
	}
	return id, true
}

// field is a JSON member that is present or absent and never null: a null in a required field is a 400.
type field[T any] struct {
	value   T
	present bool
}

var errNullNotAllowed = errors.New("quote: null is not allowed")

func (f *field[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errNullNotAllowed
	}
	f.present = true
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(&f.value)
}

type createRequest struct {
	RequestID field[string] `json:"request_id"`
	Title     field[string] `json:"title"`
}

// plainCreateRequest has the members of createRequest and none of its methods, so decoding into it does not call UnmarshalJSON
// again.
type plainCreateRequest createRequest

// UnmarshalJSON rejects a repeated member (a 400) instead of keeping the last one: the request id the client meant must be the
// one the server binds.
func (b *createRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainCreateRequest)(b))
}

// toNewQuote builds the command; fields is non-nil when a required member is absent or the request id is not a UUID. A
// well-formed body with a bad title is reported by the service, with the same codes.
func (b createRequest) toNewQuote(projectID uuid.UUID) (NewQuote, FieldErrors) {
	fields := FieldErrors{}
	in := NewQuote{ProjectID: projectID, Title: b.Title.value}
	switch id, err := uuid.Parse(b.RequestID.value); {
	case !b.RequestID.present:
		fields["request_id"] = "required"
	case err != nil || id == uuid.Nil:
		fields["request_id"] = "invalid_format"
	default:
		in.RequestID = id
	}
	if !b.Title.present {
		fields["title"] = "required"
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

// listFilterFrom reads status (the observable one, expired included), limit (1..100, default 20) and offset (0..1000000, default
// 0). A repeated or invalid parameter is a 400 (005/DD-5).
func listFilterFrom(w http.ResponseWriter, req *http.Request) (ListFilter, bool) {
	query := req.URL.Query()
	fail := func() (ListFilter, bool) {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return ListFilter{}, false
	}
	for _, values := range query {
		if len(values) > 1 {
			return fail() // a repeated parameter has no single meaning
		}
	}
	f := ListFilter{Limit: defaultListLimit}
	if v, ok := single(query, "status"); ok {
		switch status := Status(v); status {
		case StatusDraft, StatusSent, StatusApproved, StatusDiscarded, StatusExpired, StatusCancelled:
			f.Status = &status
		default:
			return fail()
		}
	}
	if v, ok := single(query, "limit"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxListLimit {
			return fail()
		}
		f.Limit = n
	}
	if v, ok := single(query, "offset"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > maxListOffset {
			return fail()
		}
		f.Offset = n
	}
	return f, true
}

func single(q url.Values, name string) (string, bool) {
	v, ok := q[name]
	if !ok {
		return "", false
	}
	return v[0], true
}

type moneyJSON struct {
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
}

type discountJSON struct {
	Kind        string     `json:"kind"`
	BasisPoints *int       `json:"basis_points,omitempty"`
	Amount      *moneyJSON `json:"amount,omitempty"`
}

type vatJSON struct {
	Kind        string `json:"kind"`
	BasisPoints *int   `json:"basis_points,omitempty"`
}

type totalsJSON struct {
	Subtotal moneyJSON `json:"subtotal"`
	Discount moneyJSON `json:"discount"`
	Net      moneyJSON `json:"net"`
	VAT      moneyJSON `json:"vat"`
	Total    moneyJSON `json:"total"`
}

type capabilitiesJSON struct {
	Edit         bool `json:"edit"`
	Duplicate    bool `json:"duplicate"`
	Discard      bool `json:"discard"`
	Cancel       bool `json:"cancel"`
	Preview      bool `json:"preview"`
	Send         bool `json:"send"`
	DownloadPDF  bool `json:"download_pdf"`
	Share        bool `json:"share"`
	RevokeLink   bool `json:"revoke_link"`
	Approve      bool `json:"approve"`
	VoidApproval bool `json:"void_approval"`
}

// documentJSON is QuoteDocumentMetadata: never the key of the object, its digest nor the snapshot.
type documentJSON struct {
	ID         uuid.UUID `json:"id"`
	CustomerID uuid.UUID `json:"customer_id"`
	Currency   string    `json:"currency"`
	SentAt     time.Time `json:"sent_at"`
	IssuedOn   string    `json:"issued_on"`
	ValidUntil string    `json:"valid_until"`
	Timezone   string    `json:"document_timezone"`
	ByteSize   int64     `json:"byte_size"`
	PageCount  int       `json:"page_count"`
}

// linkJSON is QuoteLinkMetadata: the address of the link is only in the answer of share.
type linkJSON struct {
	ID        uuid.UUID  `json:"id"`
	Status    string     `json:"status"`
	RevokedAt *time.Time `json:"revoked_at"`
}

type shareJSON struct {
	PublicPDFURL           string  `json:"public_pdf_url"`
	WhatsAppURL            *string `json:"whatsapp_url"`
	EmailURL               *string `json:"email_url"`
	AttachmentDownloadPath string  `json:"attachment_download_path"`
}

// quoteJSON is the Quote of the contract. The document and the link of a quote that was never sent, and the approval until its phase
// writes it, are null, never omitted, like the last retirement of a quote that has none.
type quoteJSON struct {
	ID               uuid.UUID         `json:"id"`
	ProjectID        uuid.UUID         `json:"project_id"`
	Number           string            `json:"number"`
	Title            string            `json:"title"`
	Currency         string            `json:"currency"`
	Status           Status            `json:"status"`
	Revision         int64             `json:"revision"`
	DuplicatedFromID *uuid.UUID        `json:"duplicated_from_id"`
	ValidityDays     int               `json:"validity_days"`
	Terms            *string           `json:"terms"`
	Observations     *string           `json:"observations"`
	Discount         *discountJSON     `json:"discount"`
	VAT              vatJSON           `json:"vat"`
	Items            []itemJSON        `json:"items"`
	PaymentTerms     []paymentTermJSON `json:"payment_terms"`
	Totals           totalsJSON        `json:"totals"`
	InvalidatedAt    *time.Time        `json:"invalidated_at"`
	InvalidationCode *string           `json:"invalidation_code"`
	Document         *documentJSON     `json:"document"`
	Link             *linkJSON         `json:"link"`
	Approval         *struct{}         `json:"approval"`
	LastRetirement   *retirementJSON   `json:"last_retirement"`
	Capabilities     capabilitiesJSON  `json:"capabilities"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type authorJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type retirementJSON struct {
	EventID     uuid.UUID      `json:"event_id"`
	Kind        RetirementKind `json:"kind"`
	Reason      *string        `json:"reason"`
	CreatedAt   time.Time      `json:"created_at"`
	ActorUserID uuid.UUID      `json:"actor_user_id"`
	Actor       authorJSON     `json:"actor"`
}

type receiptJSON struct {
	RequestID       uuid.UUID   `json:"request_id"`
	Kind            CommandKind `json:"kind"`
	QuoteID         uuid.UUID   `json:"quote_id"`
	Status          Status      `json:"status"`
	QuoteRevision   int64       `json:"quote_revision"`
	ProjectRevision int64       `json:"project_revision"`
	DocumentID      *uuid.UUID  `json:"document_id"`
	ApprovalID      *uuid.UUID  `json:"approval_id"`
	OperationID     *uuid.UUID  `json:"operation_id"`
	ScheduleID      *uuid.UUID  `json:"schedule_id"`
}

type resultJSON struct {
	Quote    quoteJSON   `json:"quote"`
	Receipt  receiptJSON `json:"receipt"`
	Warnings []string    `json:"warnings"`
}

type listJSON struct {
	Items   []quoteJSON `json:"items"`
	HasMore bool        `json:"has_more"`
}

func moneyJSONOf(m Money) moneyJSON { return moneyJSON(m) }

func quoteJSONOf(q Quote) quoteJSON {
	out := quoteJSON{ID: q.ID, ProjectID: q.ProjectID, Number: FormatNumber(q.Number), Title: q.Title, Currency: q.Currency, Status: q.Status,
		Revision: q.Revision, DuplicatedFromID: q.DuplicatedFromID, ValidityDays: q.ValidityDays, Terms: q.Terms, Observations: q.Observations,
		VAT: vatJSON(q.VAT), Items: itemsJSONOf(q.Items), PaymentTerms: paymentTermsJSONOf(q.PaymentTerms),
		Totals: totalsJSONOf(q.Totals), Discount: discountJSONOf(q.Discount),
		InvalidationCode: q.InvalidationCode, Capabilities: capabilitiesJSON(q.Capabilities), CreatedAt: q.CreatedAt.UTC(), UpdatedAt: q.UpdatedAt.UTC()}
	if q.InvalidatedAt != nil {
		at := q.InvalidatedAt.UTC()
		out.InvalidatedAt = &at
	}
	if last := q.LastRetirement; last != nil {
		out.LastRetirement = &retirementJSON{EventID: last.EventID, Kind: last.Kind, Reason: last.Reason, CreatedAt: last.CreatedAt.UTC(),
			ActorUserID: last.Actor.ID, Actor: authorJSON(last.Actor)}
	}
	if d := q.Document; d != nil {
		document := documentJSON(*d)
		document.SentAt = d.SentAt.UTC()
		out.Document = &document
	}
	if l := q.Link; l != nil {
		out.Link = &linkJSON{ID: l.ID, Status: "active"}
		if l.RevokedAt != nil {
			at := l.RevokedAt.UTC()
			out.Link.Status, out.Link.RevokedAt = "revoked", &at
		}
	}
	return out
}

func totalsJSONOf(t Totals) totalsJSON {
	return totalsJSON{Subtotal: moneyJSONOf(t.Subtotal), Discount: moneyJSONOf(t.Discount), Net: moneyJSONOf(t.Net), VAT: moneyJSONOf(t.VAT), Total: moneyJSONOf(t.Total)}
}

func discountJSONOf(d *Discount) *discountJSON {
	if d == nil {
		return nil
	}
	out := discountJSON{Kind: d.Kind, BasisPoints: d.BasisPoints}
	if d.Amount != nil {
		amount := moneyJSONOf(*d.Amount)
		out.Amount = &amount
	}
	return &out
}

func resultJSONOf(r Result) resultJSON {
	return resultJSON{Quote: quoteJSONOf(r.Quote), Receipt: receiptJSON(r.Receipt), Warnings: r.Warnings}
}

// setPDFHeaders are the headers of every PDF: a download that is never cached, indexed nor opened in place. fileName is generated by the
// server and has only letters, digits, hyphens and a dot.
func setPDFHeaders(w http.ResponseWriter, size int64, fileName string) {
	h := w.Header()
	h.Set("Content-Type", "application/pdf")
	h.Set("Content-Length", strconv.FormatInt(size, 10))
	h.Set("Content-Disposition", `attachment; filename="`+fileName+`"`)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Robots-Tag", "noindex, nofollow, noarchive")
	h.Set("Referrer-Policy", "no-referrer")
}

// streamPDF gives an emitted document whole: it has no ETag and ignores ranges and conditions, so every answer with bytes was authorized.
func streamPDF(w http.ResponseWriter, req *http.Request, pdf StoredPDF, access string, logger *slog.Logger) {
	defer func() { _ = pdf.Body.Close() }()
	setPDFHeaders(w, pdf.Size, pdf.FileName)
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, pdf.Body); err != nil {
		if req.Context().Err() != nil {
			// The headers already went out; mark the existing request log as 499.
			httpx.WriteDBError(w, req, db.ErrCanceled, logger)
			return
		}
		downloadsTotal.Add(access+"/interrupted", 1)
		logger.WarnContext(req.Context(), "quote document stream failed", "event", "quote_document_stream_failed", "access", access)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// unusableLogoDetail is for both roles: only an administrator can change the logo (contract 0.2.1).
const unusableLogoDetail = "El logo de la empresa está dañado o no se puede usar en el PDF. Un Administrador tiene que reemplazarlo o quitarlo en los datos de la empresa."

// writeError answers the error of a use case and reports whether there was one. Every refusal of state is the same 409
// invalid_state; a provider that is installed and fails, or an outcome that cannot be told, is the recoverable 503; what it does
// not recognize goes to httpx.WriteDBError, like the other modules. It never shows the cause. A logo that cannot be used is a 422 that
// says who can solve it, because trying again does not.
func writeError(w http.ResponseWriter, req *http.Request, err error, logger *slog.Logger) bool {
	if err == nil {
		return false
	}
	var fields FieldErrors
	switch {
	case errors.As(err, &fields):
		httpx.ValidationError(w, req, fields)
	case errors.Is(err, ErrUnreadableLogo):
		httpx.ValidationError(w, req, FieldErrors{"logo": "invalid_value"}, httpx.WithDetail(unusableLogoDetail))
	case errors.Is(err, authz.ErrForbidden):
		httpx.WriteProblem(w, req, httpx.CodeForbidden)
	case errors.Is(err, ErrNotFound):
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		httpx.WriteDBError(w, req, db.MapError(err), logger)
	case errors.Is(err, ErrOutcomeUnknown), errors.Is(err, ErrProviderFailed):
		httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
	case errors.Is(err, ErrInvalidState), errors.Is(err, ErrRequestConflict), errors.Is(err, ErrCapabilityUnavailable):
		httpx.WriteProblem(w, req, httpx.CodeInvalidState)
	default:
		httpx.WriteDBError(w, req, err, logger)
	}
	return true
}
