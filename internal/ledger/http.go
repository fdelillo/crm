package ledger

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/cash"
	"github.com/fdelillo/crm/internal/party"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type openingRequest struct {
	RequestID uuid.UUID `json:"request_id"`
	Balance   struct {
		AmountCents int64  `json:"amount_cents"`
		Currency    string `json:"currency"`
	} `json:"balance"`
	EffectiveOn     string `json:"effective_on"`
	Description     string `json:"description"`
	ConfirmResidual bool   `json:"confirm_residual"`
}

type receiptRequest struct {
	RequestID   uuid.UUID  `json:"request_id"`
	CustomerID  uuid.UUID  `json:"customer_id"`
	ProjectID   *uuid.UUID `json:"project_id"`
	EffectiveOn string     `json:"effective_on"`
	Amount      struct {
		AmountCents int64  `json:"amount_cents"`
		Currency    string `json:"currency"`
	} `json:"amount"`
	Description   string              `json:"description"`
	Settlements   []settlementRequest `json:"settlements"`
	ConfirmCredit bool                `json:"confirm_credit"`
}
type settlementRequest struct {
	Medium     string    `json:"medium"`
	AccountID  uuid.UUID `json:"account_id"`
	CashAmount struct {
		AmountCents int64  `json:"amount_cents"`
		Currency    string `json:"currency"`
	} `json:"cash_amount"`
	SettlementAmount *struct {
		AmountCents int64  `json:"amount_cents"`
		Currency    string `json:"currency"`
	} `json:"settlement_amount"`
}

func (r *receiptRequest) UnmarshalJSON(data []byte) error {
	type plain receiptRequest
	var wire plain
	if err := httpx.DecodeStrict(data, &wire); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for _, key := range []string{"request_id", "customer_id", "effective_on", "amount", "description", "settlements"} {
		if value, ok := raw[key]; !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("required receipt field is missing or null")
		}
	}
	if value, ok := raw["confirm_credit"]; ok && bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
		return errors.New("confirm_credit cannot be null")
	}
	var money map[string]json.RawMessage
	if err := json.Unmarshal(raw["amount"], &money); err != nil || money == nil {
		return errors.New("amount must be a money object")
	}
	for _, key := range []string{"amount_cents", "currency"} {
		if value, ok := money[key]; !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("required money field is missing or null")
		}
	}
	var parts []map[string]json.RawMessage
	if err := json.Unmarshal(raw["settlements"], &parts); err != nil {
		return err
	}
	for _, part := range parts {
		for _, key := range []string{"medium", "account_id", "cash_amount"} {
			if value, ok := part[key]; !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return errors.New("required settlement field is missing or null")
			}
		}
		if value, ok := part["settlement_amount"]; ok {
			if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
				return errors.New("settlement_amount cannot be null")
			}
			var m map[string]json.RawMessage
			if json.Unmarshal(value, &m) != nil {
				return errors.New("settlement_amount must be a money object")
			}
			for _, key := range []string{"amount_cents", "currency"} {
				if v, ok := m[key]; !ok || bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
					return errors.New("required money field is missing or null")
				}
			}
		}
	}
	*r = receiptRequest(wire)
	return nil
}

func (r *openingRequest) UnmarshalJSON(data []byte) error {
	type wire struct {
		RequestID       uuid.UUID       `json:"request_id"`
		Balance         json.RawMessage `json:"balance"`
		EffectiveOn     string          `json:"effective_on"`
		Description     string          `json:"description"`
		ConfirmResidual bool            `json:"confirm_residual"`
	}
	var value wire
	if err := httpx.DecodeStrict(data, &value); err != nil {
		return err
	}
	trimmed := bytes.TrimSpace(value.Balance)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return errors.New("opening balance must be an object")
	}
	type balance struct {
		AmountCents json.RawMessage `json:"amount_cents"`
		Currency    json.RawMessage `json:"currency"`
	}
	var rawMoney balance
	if err := httpx.DecodeStrict(trimmed, &rawMoney); err != nil {
		return err
	}
	if bytes.Equal(bytes.TrimSpace(rawMoney.AmountCents), []byte("null")) || bytes.Equal(bytes.TrimSpace(rawMoney.Currency), []byte("null")) {
		return errors.New("opening money fields cannot be null")
	}
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil {
		return err
	}
	if raw, present := members["confirm_residual"]; present && string(raw) == "null" {
		return errors.New("confirm_residual cannot be null")
	}
	var moneyAmount int64
	var moneyCurrency string
	if err := json.Unmarshal(rawMoney.AmountCents, &moneyAmount); err != nil && len(rawMoney.AmountCents) != 0 {
		return err
	}
	if err := json.Unmarshal(rawMoney.Currency, &moneyCurrency); err != nil && len(rawMoney.Currency) != 0 {
		return err
	}
	r.RequestID, r.EffectiveOn, r.Description, r.ConfirmResidual = value.RequestID, value.EffectiveOn, value.Description, value.ConfirmResidual
	r.Balance.AmountCents, r.Balance.Currency = moneyAmount, moneyCurrency
	return nil
}

func RegisterRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	RegisterPurchaseRoutes(r, service, logger)
	r.With(authz.RequirePermission(authz.PartyFinancesManage)).Get("/api/v1/ledger-operations/{operationId}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id, err := uuid.Parse(chi.URLParam(req, "operationId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		result, err := service.GetLedgerOperation(req.Context(), principal, id)
		if err != nil {
			writeLedgerError(w, req, logger, "read ledger operation", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	r.With(authz.RequirePermission(authz.CustomerReceiptsCreate)).Post("/api/v1/customer-receipts", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var body receiptRequest
		if err := httpx.DecodeJSON(w, req, &body); err != nil {
			return
		}
		if body.RequestID == uuid.Nil {
			httpx.ValidationError(w, req, map[string]string{"request_id": "invalid_value"})
			return
		}
		if body.CustomerID == uuid.Nil {
			httpx.ValidationError(w, req, map[string]string{"customer_id": "invalid_value"})
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		parts := make([]ReceiptPart, len(body.Settlements))
		for i, item := range body.Settlements {
			settled := item.CashAmount.AmountCents
			if item.SettlementAmount != nil {
				settled = item.SettlementAmount.AmountCents
			}
			settledCurrency := body.Amount.Currency
			if item.SettlementAmount != nil {
				settledCurrency = item.SettlementAmount.Currency
			}
			parts[i] = ReceiptPart{Medium: item.Medium, AccountID: item.AccountID, CashAmountCents: item.CashAmount.AmountCents, CashCurrency: item.CashAmount.Currency, SettlementAmountCents: settled, SettlementCurrency: settledCurrency, SettlementAmountProvided: item.SettlementAmount != nil}
		}
		result, err := service.CreateCustomerReceipt(req.Context(), principal, CustomerReceiptCommand{RequestID: body.RequestID, PartyID: body.CustomerID, ProjectID: body.ProjectID, TotalCents: body.Amount.AmountCents, Currency: body.Amount.Currency, EffectiveOn: body.EffectiveOn, Description: body.Description, ConfirmCredit: body.ConfirmCredit, Settlements: parts}, audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
		if err != nil {
			writeReceiptError(w, req, logger, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(result)
	})
	r.With(authz.RequirePermission(authz.BalancesView)).Get("/api/v1/customer-receipts/{receiptId}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		id, err := uuid.Parse(chi.URLParam(req, "receiptId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		result, err := service.GetCustomerReceipt(req.Context(), principal.TenantID, id)
		if err != nil {
			writeReceiptError(w, req, logger, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	r.Get("/api/v1/parties/{partyId}/ledgers/{role}", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		role := party.Role(chi.URLParam(req, "role"))
		switch role {
		case party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner:
		default:
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		if !canReadRoleLedger(principal.Role, role) {
			httpx.WriteProblem(w, req, httpx.CodeForbidden)
			return
		}
		partyID, err := uuid.Parse(chi.URLParam(req, "partyId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		var asOf *time.Time
		if raw := req.URL.Query().Get("as_of"); raw != "" {
			parsed, parseErr := time.Parse("2006-01-02", raw)
			if parseErr != nil {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return
			}
			asOf = &parsed
		}
		result, err := service.Summary(req.Context(), principal.TenantID, partyID, role, asOf)
		if err != nil {
			writeLedgerError(w, req, logger, "read party ledger summary", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	r.Get("/api/v1/parties/{partyId}/ledgers/{role}/entries", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		role := party.Role(chi.URLParam(req, "role"))
		switch role {
		case party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner:
		default:
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		if !canReadRoleLedger(principal.Role, role) {
			httpx.WriteProblem(w, req, httpx.CodeForbidden)
			return
		}
		partyID, err := uuid.Parse(chi.URLParam(req, "partyId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		query := req.URL.Query()
		filter := EntryFilter{Currency: query.Get("currency"), Status: query.Get("status"), Limit: 20}
		if filter.Status == "" {
			filter.Status = "all"
		}
		if filter.Currency != "ARS" && filter.Currency != "USD" || filter.Status != "all" && filter.Status != "active" && filter.Status != "voided" {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return
		}
		for key, target := range map[string]**time.Time{"from": &filter.From, "to": &filter.To} {
			if raw := query.Get(key); raw != "" {
				parsed, parseErr := time.Parse("2006-01-02", raw)
				if parseErr != nil {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				*target = &parsed
			}
		}
		for key, target := range map[string]*int{"limit": &filter.Limit, "offset": &filter.Offset} {
			if raw := query.Get(key); raw != "" {
				parsed, parseErr := strconv.Atoi(raw)
				if parseErr != nil {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				*target = parsed
			}
		}
		if filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 || filter.Offset > 1_000_000 {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return
		}
		if raw := query.Get("project_id"); raw != "" {
			if role != party.RoleCustomer {
				httpx.ValidationError(w, req, map[string]string{"project_id": "invalid_value"})
				return
			}
			id, parseErr := uuid.Parse(raw)
			if parseErr != nil {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return
			}
			filter.ProjectID = &id
		}
		result, err := service.Entries(req.Context(), principal.TenantID, partyID, role, filter)
		if err != nil {
			writeLedgerError(w, req, logger, "list party ledger entries", err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})
	r.With(authz.RequirePermission(authz.PartyFinancesManage), authz.RequirePermission(authz.FinancialOperationsManage)).Post("/api/v1/parties/{partyId}/ledgers/{role}/openings", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		partyID, err := uuid.Parse(chi.URLParam(req, "partyId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		role := party.Role(chi.URLParam(req, "role"))
		switch role {
		case party.RoleCustomer, party.RoleSupplier, party.RoleEmployee, party.RolePartner:
		default:
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		var body openingRequest
		if err := httpx.DecodeJSON(w, req, &body); err != nil {
			return
		}
		if body.RequestID == uuid.Nil {
			httpx.ValidationError(w, req, map[string]string{"request_id": "invalid_value"})
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		receipt, err := service.CreateOpening(req.Context(), principal, OpeningCommand{RequestID: body.RequestID, PartyID: partyID,
			Role: role, BalanceCents: body.Balance.AmountCents, Currency: body.Balance.Currency, EffectiveOn: body.EffectiveOn,
			Description: body.Description, ConfirmResidual: body.ConfirmResidual}, audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
		if err != nil {
			var fields party.FieldErrors
			switch {
			case errors.As(err, &fields):
				httpx.ValidationError(w, req, fields)
			case errors.Is(err, ErrInvalidCommand):
				httpx.ValidationError(w, req, map[string]string{"request_id": "invalid_value"})
			case errors.Is(err, ErrCommandConflict), errors.Is(err, ErrOpeningConflict):
				httpx.WriteProblem(w, req, httpx.CodeInvalidState)
			case errors.Is(err, ErrRoleUnavailable):
				httpx.WriteProblem(w, req, httpx.CodeInvalidState)
			case errors.Is(err, db.ErrNotFound), errors.Is(err, party.ErrNotFound):
				httpx.WriteProblem(w, req, httpx.CodeNotFound)
			case errors.Is(err, db.ErrUnavailable):
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			default:
				if logger != nil {
					logger.ErrorContext(req.Context(), "create party opening failed", "error", err)
				}
				httpx.WriteProblem(w, req, httpx.CodeInternal)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(receipt)
	})
}

func writeReceiptError(w http.ResponseWriter, req *http.Request, logger *slog.Logger, err error) {
	var fields party.FieldErrors
	switch {
	case errors.As(err, &fields):
		httpx.ValidationError(w, req, fields)
	case errors.Is(err, ErrReceiptCreditConfirmation), errors.Is(err, ErrReceiptConflict), errors.Is(err, ErrRoleUnavailable), errors.Is(err, cash.ErrMovementInvalidState):
		httpx.WriteProblem(w, req, httpx.CodeInvalidState)
	case errors.Is(err, db.ErrNotFound), errors.Is(err, party.ErrNotFound):
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
	case errors.Is(err, db.ErrUnavailable), errors.Is(err, ErrProjectReceiptUnavailable):
		httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
	default:
		if logger != nil {
			logger.ErrorContext(req.Context(), "customer receipt failed", "error", err)
		}
		httpx.WriteProblem(w, req, httpx.CodeInternal)
	}
}

func canReadRoleLedger(userRole authz.Role, ledgerRole party.Role) bool {
	permission := authz.PartyFinancesManage
	if ledgerRole == party.RoleCustomer {
		permission = authz.BalancesView
	}
	return authz.Can(userRole, permission)
}

func writeLedgerError(w http.ResponseWriter, req *http.Request, logger *slog.Logger, action string, err error) {
	switch {
	case errors.Is(err, db.ErrNotFound), errors.Is(err, party.ErrNotFound):
		httpx.WriteProblem(w, req, httpx.CodeNotFound)
	case errors.Is(err, db.ErrUnavailable), errors.Is(err, ErrLedgerTooLarge):
		httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
	default:
		if logger != nil {
			logger.ErrorContext(req.Context(), action, "error", err)
		}
		httpx.WriteProblem(w, req, httpx.CodeInternal)
	}
}
