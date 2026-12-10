package project

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	maxListLimit  = 100
	maxListOffset = 1000000
	maxSearchTerm = 120
)

// RegisterRoutes expects Authenticate outside the group it receives. Every route sits behind RequirePermission, so the
// permission is decided before the body is read or the project is looked up (001/INV-12).
// T-004-B104 (004/FR-007, FR-012, DD-13): list, create and read; the edit and history routes are in registerEditRoutes, the
// notes in registerNoteRoutes, the files in registerAttachmentRoutes, the archive in registerArchiveRoutes and the financial ones in registerFinancialRoutes.
// T-004-B602 (004/plan §12.1): every route of the module is counted and traced by observeOperations.
func RegisterRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(observeOperations(logger))
		registerRoutes(r, service, logger)
	})
}

func registerRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.ProjectsManage))
		r.Get("/api/v1/projects", func(w http.ResponseWriter, req *http.Request) {
			filter, ok := listFilterFrom(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.List(req.Context(), p, filter)
			if writeError(w, req, err, logger) {
				return
			}
			items := make([]projectJSON, len(page.Items))
			for i, it := range page.Items {
				items[i] = projectJSONOf(it)
			}
			writeJSON(w, http.StatusOK, listJSON{Items: items, HasMore: page.HasMore})
		})
		r.Post("/api/v1/projects", func(w http.ResponseWriter, req *http.Request) {
			var body createRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			in, fields := body.toNewProject()
			if fields != nil {
				// The rest of the fields are reported with the ones that are absent, so the form marks them all at once.
				if _, more := normalizeNewProject(in); more != nil {
					for k, v := range more {
						if _, taken := fields[k]; !taken {
							fields[k] = v
						}
					}
				}
				httpx.ValidationError(w, req, fields)
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			created, err := service.Create(req.Context(), p, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusCreated, resultJSON{Project: projectJSONOf(created), Warnings: []string{}})
		})
		r.Get("/api/v1/projects/{projectId}", func(w http.ResponseWriter, req *http.Request) {
			id, ok := projectIDParam(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			found, err := service.Get(req.Context(), p, id)
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, resultJSON{Project: projectJSONOf(found), Warnings: []string{}})
		})
	})
	registerEditRoutes(r, service, logger)
	registerNoteRoutes(r, service, logger)
	registerAttachmentRoutes(r, service, logger)
	registerArchiveRoutes(r, service, logger)
	registerFinancialRoutes(r, service, logger)
}

// field is a JSON member that is present or absent and never null: a null in a required field is a 400.
type field[T any] struct {
	value   T
	present bool
}

var errNullNotAllowed = errors.New("project: null is not allowed")

func (f *field[T]) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errNullNotAllowed
	}
	f.present = true
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(&f.value)
}

// nullable tells absent, null and a value apart: the optional members of the contract accept null.
type nullable[T any] struct {
	value   *T
	present bool
}

func (n *nullable[T]) UnmarshalJSON(data []byte) error {
	n.present = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return nil
	}
	var v T
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return err
	}
	n.value = &v
	return nil
}

type createRequest struct {
	RequestID             field[string]    `json:"request_id"`
	Name                  field[string]    `json:"name"`
	CustomerID            field[string]    `json:"customer_id"`
	Currency              field[string]    `json:"currency"`
	Address               nullable[string] `json:"address"`
	EstimatedDeliveryDate nullable[string] `json:"estimated_delivery_date"`
	Description           nullable[string] `json:"description"`
}

// plainCreateRequest has the members of createRequest and none of its methods, so decoding into it does not call
// UnmarshalJSON again.
type plainCreateRequest createRequest

// UnmarshalJSON rejects a repeated member (a 400) instead of keeping the last one: the customer or the request id the
// client meant must be the one the server binds.
func (b *createRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainCreateRequest)(b))
}

// toNewProject builds the command; fields is non-nil when a required member is absent or an id is not a UUID. A
// well-formed body with a bad value is reported by the service, with the same codes.
func (b createRequest) toNewProject() (NewProject, FieldErrors) {
	fields := FieldErrors{}
	in := NewProject{Name: b.Name.value, Currency: b.Currency.value, Address: b.Address.value,
		EstimatedDeliveryDate: b.EstimatedDeliveryDate.value, Description: b.Description.value}
	for _, m := range []struct {
		name    string
		field   field[string]
		present bool
		into    *uuid.UUID
	}{{"request_id", b.RequestID, b.RequestID.present, &in.RequestID}, {"customer_id", b.CustomerID, b.CustomerID.present, &in.CustomerID}} {
		if !m.present {
			fields[m.name] = "required"
		} else if id, err := uuid.Parse(m.field.value); err != nil || id == uuid.Nil {
			fields[m.name] = "invalid_format"
		} else {
			*m.into = id
		}
	}
	if !b.Name.present {
		fields["name"] = "required"
	}
	if !b.Currency.present {
		fields["currency"] = "required"
	}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

func listFilterFrom(w http.ResponseWriter, req *http.Request) (ListFilter, bool) {
	query := req.URL.Query()
	f := ListFilter{Limit: 20, Status: "all", Archived: "exclude"}
	fail := func() (ListFilter, bool) {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return ListFilter{}, false
	}
	for _, values := range query {
		if len(values) > 1 {
			return fail() // a repeated parameter has no single meaning
		}
	}
	paging, ok := parsePaging(query)
	if !ok {
		return fail()
	}
	f.Limit, f.Offset = paging.Limit, paging.Offset
	if v, ok := single(query, "q"); ok {
		if utf8.RuneCountInString(v) > maxSearchTerm || !utf8.ValidString(v) {
			return fail()
		}
		f.Query = v
	}
	for name, into := range map[string]**uuid.UUID{"customer_id": &f.CustomerID, "stage_id": &f.StageID} {
		if v, ok := single(query, name); ok {
			id, err := uuid.Parse(v)
			if err != nil {
				return fail()
			}
			*into = &id
		}
	}
	if v, ok := single(query, "status"); ok {
		if v != "all" && v != "open" && v != "closed" {
			return fail()
		}
		f.Status = v
	}
	if v, ok := single(query, "archived"); ok {
		if v != "exclude" && v != "include" && v != "only" {
			return fail()
		}
		f.Archived = v
	}
	if v, ok := single(query, "overdue"); ok {
		switch v {
		case "true":
			f.Overdue = true
		case "false":
		default:
			return fail()
		}
	}
	return f, true
}

// parsePaging reads limit (1..100, default 20) and offset (0..1000000, default 0), the same for the list and the histories.
func parsePaging(query url.Values) (Paging, bool) {
	paging := Paging{Limit: defaultListLimit}
	if v, ok := single(query, "limit"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxListLimit {
			return Paging{}, false
		}
		paging.Limit = n
	}
	if v, ok := single(query, "offset"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > maxListOffset {
			return Paging{}, false
		}
		paging.Offset = n
	}
	return paging, true
}

func single(q url.Values, name string) (string, bool) {
	v, ok := q[name]
	if !ok {
		return "", false
	}
	return v[0], true
}

func projectIDParam(w http.ResponseWriter, req *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(req, "projectId"))
	if err != nil {
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
		return uuid.Nil, false
	}
	return id, true
}

type customerJSON struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Archived   bool      `json:"archived"`
	RoleActive bool      `json:"role_active"`
}

type stageJSON struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Color    string    `json:"color"`
	Position int       `json:"position"`
	Active   bool      `json:"active"`
}

type capabilitiesJSON struct {
	FinancialSummary  bool `json:"financial_summary"`
	AdjustmentHistory bool `json:"adjustment_history"`
	Adjustments       bool `json:"adjustments"`
	PaymentSchedule   bool `json:"payment_schedule"`
	Costs             bool `json:"costs"`
}

type projectJSON struct {
	ID                    uuid.UUID        `json:"id"`
	Number                string           `json:"number"`
	Name                  string           `json:"name"`
	Customer              customerJSON     `json:"customer"`
	Stage                 stageJSON        `json:"stage"`
	Currency              string           `json:"currency"`
	Address               *string          `json:"address"`
	EstimatedDeliveryDate *string          `json:"estimated_delivery_date"`
	Description           *string          `json:"description"`
	Origin                string           `json:"origin"`
	Revision              int64            `json:"revision"`
	Archived              bool             `json:"archived"`
	Closed                bool             `json:"closed"`
	DeliveryOverdue       bool             `json:"delivery_overdue"`
	Capabilities          capabilitiesJSON `json:"capabilities"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}

type resultJSON struct {
	Project  projectJSON `json:"project"`
	Warnings []string    `json:"warnings"`
}

type listJSON struct {
	Items   []projectJSON `json:"items"`
	HasMore bool          `json:"has_more"`
}

func projectJSONOf(p Project) projectJSON {
	return projectJSON{ID: p.ID, Number: formatNumber(p.Number), Name: p.Name,
		Customer: customerJSON{ID: p.Customer.ID, Name: p.Customer.Name, Archived: p.Customer.Archived, RoleActive: p.Customer.RoleActive},
		Stage: stageJSON{ID: p.Stage.ID, Name: p.Stage.Name, Type: string(p.Stage.Type), Color: string(p.Stage.Color), Position: p.Stage.Position,
			Active: p.Stage.Active},
		Currency: p.Currency, Address: p.Address, EstimatedDeliveryDate: p.EstimatedDeliveryDate, Description: p.Description, Origin: p.Origin,
		Revision: p.Revision, Archived: p.Archived, Closed: p.Closed, DeliveryOverdue: p.DeliveryOverdue,
		Capabilities: capabilitiesJSON(p.Capabilities), CreatedAt: p.CreatedAt.UTC(), UpdatedAt: p.UpdatedAt.UTC()}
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

// writeError answers the error of a use case and reports whether there was one. Every refusal of state is the same 409
// invalid_state; what it does not recognize goes to httpx.WriteDBError, like the other modules.
func writeError(w http.ResponseWriter, req *http.Request, err error, logger *slog.Logger) bool {
	if err == nil {
		return false
	}
	var fields FieldErrors
	switch {
	case errors.As(err, &fields):
		httpx.ValidationError(w, req, fields)
	case errors.Is(err, authz.ErrForbidden):
		httpx.WriteProblem(w, req, httpx.CodeForbidden)
	case errors.Is(err, ErrNotFound):
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
	case errors.Is(err, ErrMalformedChanges), errors.Is(err, ErrMalformedUpload):
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
	case errors.Is(err, ErrAttachmentTooLarge):
		httpx.WriteProblem(w, req, httpx.CodePayloadTooLarge)
	case errors.Is(err, ErrAttachmentUnsupportedType):
		httpx.WriteProblem(w, req, httpx.CodeUnsupportedMediaType)
	case errors.Is(err, ErrAttachmentInvalidImage):
		httpx.ValidationError(w, req, map[string]string{"file": "invalid_value"})
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		httpx.WriteDBError(w, req, db.MapError(err), logger)
	case errors.Is(err, objectstore.ErrUnavailable), errors.Is(err, ErrOutcomeUnknown), errors.Is(err, ErrObjectMissing):
		// The store is the part that failed (or an outcome that cannot be told): the same recoverable 503 whose state is kept, never
		// a 404 of the project. The cause is not shown and the error, which can carry the endpoint, is not logged here.
		httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
	case errors.Is(err, ErrInvalidState), errors.Is(err, ErrRequestConflict), errors.Is(err, ErrCapabilityUnavailable):
		httpx.WriteProblem(w, req, httpx.CodeInvalidState)
	default:
		httpx.WriteDBError(w, req, err, logger)
	}
	return true
}
