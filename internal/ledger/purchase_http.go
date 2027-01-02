package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type purchaseRequest struct {
	RequestID   uuid.UUID `json:"request_id"`
	SupplierID  uuid.UUID `json:"supplier_id"`
	EffectiveOn string    `json:"effective_on"`
	Purchase    struct {
		Amount struct {
			AmountCents int64  `json:"amount_cents"`
			Currency    string `json:"currency"`
		} `json:"amount"`
		CategoryID    uuid.UUID `json:"category_id"`
		Description   string    `json:"description"`
		ReceiptNumber *string   `json:"receipt_number"`
		DueOn         *string   `json:"due_on"`
		Allocations   []struct {
			ProjectID uuid.UUID `json:"project_id"`
			Amount    *struct {
				AmountCents int64  `json:"amount_cents"`
				Currency    string `json:"currency"`
			} `json:"amount"`
			BasisPoints *int32 `json:"basis_points"`
		} `json:"allocations"`
	} `json:"purchase"`
	Malformed bool `json:"-"`
}

func (p *purchaseRequest) UnmarshalJSON(data []byte) error {
	type requestAlias purchaseRequest
	var decoded requestAlias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	for _, key := range []string{"request_id", "supplier_id", "effective_on", "purchase"} {
		if bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) {
			decoded.Malformed = true
		}
	}
	var purchaseFields map[string]json.RawMessage
	if raw, ok := fields["purchase"]; ok && json.Unmarshal(raw, &purchaseFields) == nil {
		for _, key := range []string{"amount", "category_id", "description"} {
			if bytes.Equal(bytes.TrimSpace(purchaseFields[key]), []byte("null")) {
				decoded.Malformed = true
			}
		}
		if raw, ok := purchaseFields["amount"]; ok && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			var amountFields map[string]json.RawMessage
			if json.Unmarshal(raw, &amountFields) == nil {
				if amountRaw, ok := amountFields["amount_cents"]; ok && bytes.Equal(bytes.TrimSpace(amountRaw), []byte("null")) {
					decoded.Malformed = true
				}
			}
		}
		if raw, ok := purchaseFields["allocations"]; ok && !bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			var allocations []map[string]json.RawMessage
			if json.Unmarshal(raw, &allocations) == nil {
				for _, allocation := range allocations {
					amountRaw, hasAmount := allocation["amount"]
					basisPointsRaw, hasBasisPoints := allocation["basis_points"]
					if hasAmount && hasBasisPoints && !bytes.Equal(bytes.TrimSpace(amountRaw), []byte("null")) && !bytes.Equal(bytes.TrimSpace(basisPointsRaw), []byte("null")) {
						decoded.Malformed = true
					}
					if amountRaw, ok := allocation["amount"]; ok && !bytes.Equal(bytes.TrimSpace(amountRaw), []byte("null")) {
						var amountFields map[string]json.RawMessage
						if json.Unmarshal(amountRaw, &amountFields) == nil {
							if centsRaw, ok := amountFields["amount_cents"]; ok && bytes.Equal(bytes.TrimSpace(centsRaw), []byte("null")) {
								decoded.Malformed = true
							}
							currencyRaw, ok := amountFields["currency"]
							if !ok || bytes.Equal(bytes.TrimSpace(currencyRaw), []byte("null")) {
								decoded.Malformed = true
							}
						}
					}
				}
			}
		}
	}
	*p = purchaseRequest(decoded)
	return nil
}

type PurchasePage struct {
	Items   []Purchase `json:"items"`
	HasMore bool       `json:"has_more"`
}

func RegisterPurchaseRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.With(authz.RequirePermission(authz.FinancialOperationsManage), authz.RequirePermission(authz.PartyFinancesManage)).Post("/api/v1/purchases", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var body purchaseRequest
		if err := httpx.DecodeJSON(w, req, &body); err != nil {
			return
		}
		if body.RequestID == uuid.Nil {
			httpx.ValidationError(w, req, map[string]string{"request_id": "invalid_value"})
			return
		}
		allocations := make([]PurchaseAllocationInput, len(body.Purchase.Allocations))
		for i, item := range body.Purchase.Allocations {
			allocations[i] = PurchaseAllocationInput{ProjectID: item.ProjectID}
			if item.Amount != nil {
				allocations[i].Mode = "amount"
				allocations[i].AmountCents = item.Amount.AmountCents
				allocations[i].Currency = item.Amount.Currency
			} else if item.BasisPoints != nil {
				allocations[i].Mode = "percentage"
				allocations[i].BasisPoints = *item.BasisPoints
			}
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		created, err := service.CreatePurchase(req.Context(), principal, PurchaseCommand{RequestID: body.RequestID, SupplierID: body.SupplierID, EffectiveOn: body.EffectiveOn, AmountCents: body.Purchase.Amount.AmountCents, Currency: body.Purchase.Amount.Currency, CategoryID: body.Purchase.CategoryID, Description: body.Purchase.Description, ReceiptNumber: body.Purchase.ReceiptNumber, DueOn: body.Purchase.DueOn, Allocations: allocations, Malformed: body.Malformed}, audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
		if err != nil {
			writePurchaseError(w, req, logger, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(created)
	})
	r.With(authz.RequirePermission(authz.PartyFinancesManage)).Get("/api/v1/purchases/{purchaseId}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id, err := uuid.Parse(chi.URLParam(req, "purchaseId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		result, err := service.GetPurchase(req.Context(), principal, id)
		if err != nil {
			writePurchaseError(w, req, logger, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	r.With(authz.RequirePermission(authz.PartyFinancesManage)).Get("/api/v1/purchases", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		supplierID, err := uuid.Parse(req.URL.Query().Get("supplier_id"))
		if err != nil {
			httpx.ValidationError(w, req, map[string]string{"supplier_id": "invalid_value"})
			return
		}
		limit, offset := 20, 0
		if value := req.URL.Query().Get("limit"); value != "" {
			limit, err = strconv.Atoi(value)
			if err != nil || limit < 1 || limit > 100 {
				httpx.ValidationError(w, req, map[string]string{"limit": "invalid_value"})
				return
			}
		}
		if value := req.URL.Query().Get("offset"); value != "" {
			offset, err = strconv.Atoi(value)
			if err != nil || offset < 0 || offset > 1_000_000 {
				httpx.ValidationError(w, req, map[string]string{"offset": "invalid_value"})
				return
			}
		}
		currency := req.URL.Query().Get("currency")
		if currency != "" && currency != "ARS" && currency != "USD" {
			httpx.ValidationError(w, req, map[string]string{"currency": "invalid_value"})
			return
		}
		pendingOnly := false
		if value := req.URL.Query().Get("pending_only"); value != "" {
			pendingOnly, err = strconv.ParseBool(value)
			if err != nil {
				httpx.ValidationError(w, req, map[string]string{"pending_only": "invalid_value"})
				return
			}
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		page, err := service.ListPurchases(req.Context(), principal, supplierID, currency, pendingOnly, limit, offset)
		if err != nil {
			writePurchaseError(w, req, logger, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(page)
	})
}

func writePurchaseError(w http.ResponseWriter, req *http.Request, logger *slog.Logger, err error) {
	var fields party.FieldErrors
	switch {
	case errors.As(err, &fields):
		httpx.ValidationError(w, req, fields)
	case errors.Is(err, ErrInvalidPurchase):
		httpx.ValidationError(w, req, map[string]string{"purchase": "invalid_value"})
	case errors.Is(err, ErrMalformedPurchase):
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
	case errors.Is(err, ErrCommandConflict), errors.Is(err, ErrRoleUnavailable), errors.Is(err, ErrCostProjectArchived), errors.Is(err, ErrCostProjectUnavailable), errors.Is(err, ErrDuplicatePurchaseProject):
		httpx.WriteProblem(w, req, httpx.CodeInvalidState)
	case errors.Is(err, db.ErrNotFound), errors.Is(err, party.ErrNotFound):
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
	case errors.Is(err, db.ErrUnavailable):
		httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
	default:
		if logger != nil {
			logger.ErrorContext(req.Context(), "purchase request failed", "error", err)
		}
		httpx.WriteProblem(w, req, httpx.CodeInternal)
	}
}
