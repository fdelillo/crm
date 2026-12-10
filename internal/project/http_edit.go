package project

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// registerEditRoutes installs the correction of a project, the change of stage and the two histories. Like every route of the
// module they sit behind projects.manage, decided before the id is read; and a mutation looks the project up before it reads
// the body, so a project that is not the company's is a 404 whatever the body says (004/DD-13).
// T-004-B202 (004/US-1.2, US-1.3, FR-002, FR-013, FR-016, DD-13)
func registerEditRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.ProjectsManage))
		r.Patch("/api/v1/projects/{projectId}", func(w http.ResponseWriter, req *http.Request) {
			id, p, ok := ownedProject(w, req, service, logger)
			if !ok {
				return
			}
			var body updateRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			if !body.anyEditable() {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return
			}
			in, fields := body.toChanges()
			if fields != nil {
				// The rest of the fields are reported with the ones that are absent, so the form marks them all at once.
				if _, more := normalizeChanges(in); more != nil {
					for k, v := range more {
						if _, taken := fields[k]; !taken {
							fields[k] = v
						}
					}
				}
				httpx.ValidationError(w, req, fields)
				return
			}
			res, err := service.Update(req.Context(), p, id, in, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, resultJSONOf(res))
		})
		r.Put("/api/v1/projects/{projectId}/stage", func(w http.ResponseWriter, req *http.Request) {
			id, p, ok := ownedProject(w, req, service, logger)
			if !ok {
				return
			}
			var body stageMoveRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			revision, stageID, fields := body.toMove()
			if fields != nil {
				httpx.ValidationError(w, req, fields)
				return
			}
			res, err := service.MoveStage(req.Context(), p, id, revision, stageID, RequestMeta{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if writeError(w, req, err, logger) {
				return
			}
			writeJSON(w, http.StatusOK, resultJSONOf(res))
		})
		r.Get("/api/v1/projects/{projectId}/stage-history", func(w http.ResponseWriter, req *http.Request) {
			id, ok := projectIDParam(w, req)
			if !ok {
				return
			}
			paging, ok := pagingFrom(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.StageHistory(req.Context(), p, id, paging)
			if writeError(w, req, err, logger) {
				return
			}
			items := make([]stageChangeJSON, len(page.Items))
			for i, it := range page.Items {
				items[i] = stageChangeJSON{ID: it.ID, From: snapshotJSONOf(it.From), To: *snapshotJSONOf(&it.To), Author: authorJSON(it.Author), CreatedAt: it.CreatedAt}
			}
			writeJSON(w, http.StatusOK, stageChangeListJSON{Items: items, HasMore: page.HasMore})
		})
		r.Get("/api/v1/projects/{projectId}/currency-history", func(w http.ResponseWriter, req *http.Request) {
			id, ok := projectIDParam(w, req)
			if !ok {
				return
			}
			paging, ok := pagingFrom(w, req)
			if !ok {
				return
			}
			p, _ := authz.PrincipalFrom(req.Context())
			page, err := service.CurrencyHistory(req.Context(), p, id, paging)
			if writeError(w, req, err, logger) {
				return
			}
			items := make([]currencyChangeJSON, len(page.Items))
			for i, it := range page.Items {
				items[i] = currencyChangeJSON{ID: it.ID, ProjectID: it.ProjectID, ProjectRevision: it.ProjectRevision, FromCurrency: it.From, ToCurrency: it.To,
					Reason: it.Reason, Author: authorJSON(it.Author), CreatedAt: it.CreatedAt}
			}
			writeJSON(w, http.StatusOK, currencyChangeListJSON{Items: items, HasMore: page.HasMore})
		})
	})
}

// ownedProject reads the id of the path and checks the project is the company's before anything else of the request is read.
func ownedProject(w http.ResponseWriter, req *http.Request, service *Service, logger *slog.Logger) (uuid.UUID, authz.Principal, bool) {
	id, ok := projectIDParam(w, req)
	if !ok {
		return uuid.Nil, authz.Principal{}, false
	}
	p, _ := authz.PrincipalFrom(req.Context())
	if writeError(w, req, service.Exists(req.Context(), p, id), logger) {
		return uuid.Nil, authz.Principal{}, false
	}
	return id, p, true
}

// pagingFrom is the limit and offset of a history; a repeated or invalid parameter is a 400.
func pagingFrom(w http.ResponseWriter, req *http.Request) (Paging, bool) {
	query := req.URL.Query()
	for _, values := range query {
		if len(values) > 1 {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return Paging{}, false
		}
	}
	paging, ok := parsePaging(query)
	if !ok {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
	}
	return paging, ok
}

type updateRequest struct {
	ExpectedRevision      field[int64]     `json:"expected_revision"`
	Name                  field[string]    `json:"name"`
	CustomerID            field[string]    `json:"customer_id"`
	Currency              field[string]    `json:"currency"`
	CurrencyChangeReason  field[string]    `json:"currency_change_reason"`
	Address               nullable[string] `json:"address"`
	EstimatedDeliveryDate nullable[string] `json:"estimated_delivery_date"`
	Description           nullable[string] `json:"description"`
}

// anyEditable says whether the body names something besides the revision: with nothing to correct the request is malformed,
// whatever else is wrong with it.
func (b updateRequest) anyEditable() bool {
	return b.Name.present || b.CustomerID.present || b.Currency.present || b.CurrencyChangeReason.present ||
		b.Address.present || b.EstimatedDeliveryDate.present || b.Description.present
}

// toChanges builds the command; fields is non-nil when the revision is absent or the customer is not a UUID. A well-formed body
// with a bad value is reported by the service, with the same codes.
func (b updateRequest) toChanges() (ProjectChanges, FieldErrors) {
	fields := FieldErrors{}
	in := ProjectChanges{ExpectedRevision: b.ExpectedRevision.value}
	if !b.ExpectedRevision.present {
		fields["expected_revision"] = "required"
	}
	if b.Name.present {
		in.Name = &b.Name.value
	}
	if b.Currency.present {
		in.Currency = &b.Currency.value
	}
	if b.CurrencyChangeReason.present {
		in.CurrencyChangeReason = &b.CurrencyChangeReason.value
	}
	if b.CustomerID.present {
		if id, err := uuid.Parse(b.CustomerID.value); err != nil || id == uuid.Nil {
			fields["customer_id"] = "invalid_format"
		} else {
			in.CustomerID = &id
		}
	}
	in.Address = Patch[*string]{Set: b.Address.present, Value: b.Address.value}
	in.EstimatedDeliveryDate = Patch[*string]{Set: b.EstimatedDeliveryDate.present, Value: b.EstimatedDeliveryDate.value}
	in.Description = Patch[*string]{Set: b.Description.present, Value: b.Description.value}
	if len(fields) == 0 {
		return in, nil
	}
	return in, fields
}

type stageMoveRequest struct {
	ExpectedRevision field[int64]  `json:"expected_revision"`
	StageID          field[string] `json:"stage_id"`
}

func (b stageMoveRequest) toMove() (int64, uuid.UUID, FieldErrors) {
	fields := FieldErrors{}
	var stageID uuid.UUID
	if !b.ExpectedRevision.present {
		fields["expected_revision"] = "required"
	} else if b.ExpectedRevision.value < 1 || b.ExpectedRevision.value > maxRevisionValue {
		fields["expected_revision"] = "invalid_value"
	}
	if !b.StageID.present {
		fields["stage_id"] = "required"
	} else if id, err := uuid.Parse(b.StageID.value); err != nil || id == uuid.Nil {
		fields["stage_id"] = "invalid_format"
	} else {
		stageID = id
	}
	if len(fields) > 0 {
		return 0, uuid.Nil, fields
	}
	return b.ExpectedRevision.value, stageID, nil
}

func resultJSONOf(r Result) resultJSON {
	warnings := make([]string, len(r.Warnings))
	for i, w := range r.Warnings {
		warnings[i] = string(w)
	}
	return resultJSON{Project: projectJSONOf(r.Project), Warnings: warnings}
}

type authorJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type stageSnapshotJSON struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Type string    `json:"type"`
}

func snapshotJSONOf(s *StageSnapshot) *stageSnapshotJSON {
	if s == nil {
		return nil
	}
	return &stageSnapshotJSON{ID: s.ID, Name: s.Name, Type: s.Type}
}

type stageChangeJSON struct {
	ID        uuid.UUID          `json:"id"`
	From      *stageSnapshotJSON `json:"from"`
	To        stageSnapshotJSON  `json:"to"`
	Author    authorJSON         `json:"author"`
	CreatedAt time.Time          `json:"created_at"`
}

type stageChangeListJSON struct {
	Items   []stageChangeJSON `json:"items"`
	HasMore bool              `json:"has_more"`
}

type currencyChangeJSON struct {
	ID              uuid.UUID  `json:"id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	ProjectRevision int64      `json:"project_revision"`
	FromCurrency    string     `json:"from_currency"`
	ToCurrency      string     `json:"to_currency"`
	Reason          string     `json:"reason"`
	Author          authorJSON `json:"author"`
	CreatedAt       time.Time  `json:"created_at"`
}

type currencyChangeListJSON struct {
	Items   []currencyChangeJSON `json:"items"`
	HasMore bool                 `json:"has_more"`
}

type plainUpdateRequest updateRequest

// UnmarshalJSON rejects a repeated member (a 400) instead of keeping the last one, as the creation does.
func (b *updateRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainUpdateRequest)(b))
}

type plainStageMoveRequest stageMoveRequest

func (b *stageMoveRequest) UnmarshalJSON(data []byte) error {
	return httpx.DecodeStrict(data, (*plainStageMoveRequest)(b))
}
