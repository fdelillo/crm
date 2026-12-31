package cash

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/operation"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type directMovementRequest struct {
	RequestID   uuid.UUID  `json:"request_id"`
	EffectiveOn string     `json:"effective_on"`
	AccountID   uuid.UUID  `json:"account_id"`
	Amount      Money      `json:"amount"`
	CategoryID  uuid.UUID  `json:"category_id"`
	Description string     `json:"description"`
	PartyID     *uuid.UUID `json:"party_id"`
}

type directExpenseRequest struct {
	directMovementRequest
	Allocations json.RawMessage `json:"allocations"`
}

type allocationRequest struct {
	ProjectID   uuid.UUID `json:"project_id"`
	Amount      *Money    `json:"amount"`
	BasisPoints *int32    `json:"basis_points"`
}

func RegisterRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.CustomerReceiptsCreate))
		r.Get("/api/v1/money-account-options", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			filter, ok := optionFilterFrom(w, req)
			if !ok {
				return
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			page, err := service.AccountOptions(req.Context(), principal, filter)
			if err != nil {
				if errors.Is(err, ErrInvalidOptions) {
					httpx.ValidationError(w, req, map[string]string{"currency": "invalid_value"})
					return
				}
				writeCashError(w, req, err, logger)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(page)
		})
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Get("/api/v1/operations/{operationId}", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			operationID, err := uuid.Parse(chi.URLParam(req, "operationId"))
			if err != nil {
				httpx.WriteProblem(w, req, httpx.CodeNotFound)
				return
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			operation, err := service.GetOperation(req.Context(), principal, operationID)
			if err != nil {
				writeCashError(w, req, err, logger)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(operation)
		})
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Get("/api/v1/money-accounts/{accountId}/movements", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			accountID, err := uuid.Parse(chi.URLParam(req, "accountId"))
			if err != nil {
				httpx.WriteProblem(w, req, httpx.CodeNotFound)
				return
			}
			filter, ok := historyFilterFrom(w, req)
			if !ok {
				return
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			page, err := service.MovementHistory(req.Context(), principal, accountID, filter)
			if err != nil {
				if errors.Is(err, ErrInvalidHistory) {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				writeCashError(w, req, err, logger)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(page)
		})
		r.Post("/api/v1/money-accounts", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			var input CreateAccountCommand
			if err := httpx.DecodeJSON(w, req, &input); err != nil {
				return
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			receipt, err := service.CreateAccount(req.Context(), principal, input, audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if err != nil {
				var fields AccountFields
				if errors.As(err, &fields) {
					httpx.ValidationError(w, req, fields)
					return
				}
				if errors.Is(err, ErrCommandConflict) {
					httpx.WriteProblem(w, req, httpx.CodeInvalidState)
					return
				}
				if errors.Is(err, ErrAccountNameTaken) {
					httpx.WriteProblem(w, req, httpx.CodeNameTaken)
					return
				}
				writeCashError(w, req, err, logger)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(receipt)
		})
		r.Get("/api/v1/money-accounts", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			filter, ok := panelFilterFrom(w, req)
			if !ok {
				return
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			panel, err := service.AccountPanel(req.Context(), principal, filter)
			if err != nil {
				if errors.Is(err, ErrInvalidPanel) {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				writePanelError(w, req, err, logger)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(panel)
		})
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Get("/api/v1/money-accounts/{accountId}", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			accountID, err := uuid.Parse(chi.URLParam(req, "accountId"))
			if err != nil {
				httpx.WriteProblem(w, req, httpx.CodeNotFound)
				return
			}
			query := req.URL.Query()
			if len(query["as_of"]) > 1 {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return
			}
			var asOf *time.Time
			if raw := query.Get("as_of"); raw != "" {
				date, parseErr := time.Parse("2006-01-02", raw)
				if parseErr != nil {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				asOf = &date
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			account, err := service.GetAccount(req.Context(), principal, accountID, asOf)
			if err != nil {
				writeCashError(w, req, err, logger)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(account)
		})
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MovementsVoid))
		r.Post("/api/v1/operations/{operationId}/void", func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			operationID, err := uuid.Parse(chi.URLParam(req, "operationId"))
			if err != nil {
				httpx.WriteProblem(w, req, httpx.CodeNotFound)
				return
			}
			var input VoidCommand
			if err := httpx.DecodeJSON(w, req, &input); err != nil {
				return
			}
			if service == nil {
				httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
				return
			}
			principal, _ := authz.PrincipalFrom(req.Context())
			receipt, err := service.VoidOperation(req.Context(), principal, operationID, input,
				audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()})
			if err != nil {
				var fields AccountFields
				switch {
				case errors.As(err, &fields):
					httpx.ValidationError(w, req, fields)
				case errors.Is(err, ErrVoidInvalidState), errors.Is(err, ErrVoidBalanceRange), errors.Is(err, ErrCommandConflict):
					httpx.WriteProblem(w, req, httpx.CodeInvalidState)
				default:
					writeCashError(w, req, err, logger)
				}
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(receipt)
		})
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Use(authz.RequirePermission(authz.FinancialOperationsManage))
		r.Post("/api/v1/cash-incomes", directMovementHandler(service, logger, true))
		r.Post("/api/v1/cash-expenses", directMovementHandler(service, logger, false))
	})
	registerUnavailableRoutes(r, service, logger)
}

// T-006-B202 (C1–C11): direct endpoints authorize, validate, and publish one atomic operation.
func directMovementHandler(service *Service, logger *slog.Logger, income bool) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var input DirectMovementCommand
		if income {
			var body directMovementRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			input = DirectMovementCommand{RequestID: body.RequestID, EffectiveOn: body.EffectiveOn, AccountID: body.AccountID,
				Amount: body.Amount, CategoryID: body.CategoryID, Description: body.Description, PartyID: body.PartyID}
		} else {
			var body directExpenseRequest
			if err := httpx.DecodeJSON(w, req, &body); err != nil {
				return
			}
			input = DirectMovementCommand{RequestID: body.RequestID, EffectiveOn: body.EffectiveOn, AccountID: body.AccountID,
				Amount: body.Amount, CategoryID: body.CategoryID, Description: body.Description, PartyID: body.PartyID}
			if len(body.Allocations) != 0 {
				if string(body.Allocations) == "null" {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				var rows []allocationRequest
				decoder := json.NewDecoder(bytes.NewReader(body.Allocations))
				decoder.DisallowUnknownFields()
				if err := decoder.Decode(&rows); err != nil || rows == nil {
					httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
					return
				}
				if len(rows) > 100 {
					httpx.ValidationError(w, req, AccountFields{"allocations": "invalid_value"})
					return
				}
				input.Allocations = make([]AllocationInput, len(rows))
				for i, row := range rows {
					field := "allocations." + strconv.Itoa(i) + "."
					if row.ProjectID == uuid.Nil {
						httpx.ValidationError(w, req, AccountFields{field + "project_id": "invalid_value"})
						return
					}
					if row.Amount != nil && row.BasisPoints != nil {
						httpx.ValidationError(w, req, AccountFields{field + "basis_points": "invalid_value"})
						return
					}
					if row.Amount == nil && row.BasisPoints == nil {
						httpx.ValidationError(w, req, AccountFields{field + "amount": "invalid_value"})
						return
					}
					if row.BasisPoints != nil && (*row.BasisPoints < 1 || *row.BasisPoints > 10000) {
						httpx.ValidationError(w, req, AccountFields{field + "basis_points": "invalid_value"})
						return
					}
					if row.Amount != nil && (row.Amount.AmountCents < 1 || row.Amount.AmountCents > MaxSafeAmount ||
						(row.Amount.Currency != "ARS" && row.Amount.Currency != "USD")) {
						httpx.ValidationError(w, req, AccountFields{field + "amount": "invalid_value"})
						return
					}
					input.Allocations[i].ProjectID = row.ProjectID
					if row.Amount != nil {
						input.Allocations[i].Amount = *row.Amount
					}
					if row.BasisPoints != nil {
						input.Allocations[i].BasisPoints = *row.BasisPoints
					}
				}
				if input.Amount.AmountCents < 1 || input.Amount.AmountCents > MaxSafeAmount ||
					(input.Amount.Currency != "ARS" && input.Amount.Currency != "USD") {
					httpx.ValidationError(w, req, AccountFields{"amount": "invalid_value"})
					return
				}
				if _, field, err := MaterializeAllocationsWithField(input.Amount.AmountCents, Currency(input.Amount.Currency), input.Allocations); err != nil {
					if field != "" {
						httpx.ValidationError(w, req, AccountFields{field: "invalid_value"})
					} else {
						httpx.ValidationError(w, req, AccountFields{"allocations": "invalid_value"})
					}
					return
				}
			}
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		meta := audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()}
		var receipt CommandReceipt
		var err error
		if income {
			receipt, err = service.CreateIncome(req.Context(), principal, input, meta)
		} else {
			receipt, err = service.CreateExpense(req.Context(), principal, input, meta)
		}
		if err != nil {
			var fields AccountFields
			switch {
			case errors.As(err, &fields):
				httpx.ValidationError(w, req, fields)
			case errors.Is(err, ErrCommandConflict), errors.Is(err, ErrMovementInvalidState):
				httpx.WriteProblem(w, req, httpx.CodeInvalidState)
			default:
				writeCashError(w, req, err, logger)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(receipt)
	}
}

func writeCashError(w http.ResponseWriter, req *http.Request, err error, logger *slog.Logger) {
	if errors.Is(err, operation.ErrVoidOwnerMisconfigured) || errors.Is(err, operation.ErrVoidOwnerUnavailable) || errors.Is(err, operation.ErrReconciliationUnavailable) {
		httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
		return
	}
	if errors.Is(err, ErrOpeningIntegrity) && logger != nil {
		logger.ErrorContext(req.Context(), "cash opening integrity failure", "event", "cash_opening_integrity_failure")
	}
	if errors.Is(err, ErrCostIntegrity) && logger != nil {
		logger.ErrorContext(req.Context(), "cash direct cost integrity failure", "event", "cash_direct_cost_integrity_failure")
	}
	if errors.Is(err, authz.ErrForbidden) {
		httpx.WriteProblem(w, req, httpx.CodeForbidden)
		return
	}
	httpx.WriteDBError(w, req, err, logger)
}

func writePanelError(w http.ResponseWriter, req *http.Request, err error, logger *slog.Logger) {
	if errors.Is(err, ErrAsOfSubtotalOutOfRange) {
		httpx.ValidationError(w, req, map[string]string{"as_of": "out_of_range"})
		return
	}
	writeCashError(w, req, err, logger)
}

var ErrInvalidPagination = errors.New("cash: invalid pagination")

func parsePagination(query url.Values) (limit, offset int, err error) {
	if len(query["limit"]) > 1 || len(query["offset"]) > 1 {
		return 0, 0, ErrInvalidPagination
	}
	for key, target := range map[string]*int{"limit": &limit, "offset": &offset} {
		raw := query.Get(key)
		if raw == "" {
			continue
		}
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || (key == "limit" && (value < 1 || value > maxOptionLimit)) || (key == "offset" && (value < 0 || value > maxOptionOffset)) {
			return 0, 0, ErrInvalidPagination
		}
		*target = value
	}
	return limit, offset, nil
}

func registerUnavailableRoutes(r chi.Router, service *Service, logger *slog.Logger) {
	accountGuard := func(w http.ResponseWriter, req *http.Request) bool {
		accountID, err := uuid.Parse(chi.URLParam(req, "accountId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return false
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return false
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		if _, err := service.GetAccount(req.Context(), principal, accountID, nil); err != nil {
			writeCashError(w, req, err, logger)
			return false
		}
		return true
	}
	operationGuard := func(w http.ResponseWriter, req *http.Request) bool {
		operationID, err := uuid.Parse(chi.URLParam(req, "operationId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return false
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return false
		}
		principal, _ := authz.PrincipalFrom(req.Context())
		if _, err := service.GetOperation(req.Context(), principal, operationID); err != nil {
			writeCashError(w, req, err, logger)
			return false
		}
		return true
	}
	accountUnavailable := func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if accountGuard(w, req) {
			httpx.WriteProblem(w, req, httpx.CodeInvalidState)
		}
	}
	operationUnavailable := func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if operationGuard(w, req) {
			httpx.WriteProblem(w, req, httpx.CodeInvalidState)
		}
	}
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Patch("/api/v1/money-accounts/{accountId}", accountUpdateHandler(service, logger))
		r.Post("/api/v1/money-accounts/{accountId}/archive", accountLifecycleHandler(service, logger, true))
		r.Post("/api/v1/money-accounts/{accountId}/restore", accountLifecycleHandler(service, logger, false))
		r.Post("/api/v1/money-accounts/{accountId}/cash-count-preview", accountUnavailable)
		r.Get("/api/v1/money-accounts/{accountId}/cash-counts", accountUnavailable)
		r.Post("/api/v1/money-accounts/{accountId}/cash-counts", accountUnavailable)
		r.Get("/api/v1/operations/{operationId}/attachments", operationUnavailable)
		r.Post("/api/v1/operations/{operationId}/attachments", operationUnavailable)
		r.Delete("/api/v1/operations/{operationId}/attachments/{attachmentId}", operationUnavailable)
		r.Get("/api/v1/operations/{operationId}/attachments/{attachmentId}/content", operationUnavailable)
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Use(authz.RequirePermission(authz.FinancialOperationsManage))
		r.Post("/api/v1/money-accounts/{accountId}/opening", accountOpeningHandler(service, logger))
	})
	r.Group(func(r chi.Router) {
		r.Use(authz.RequirePermission(authz.MoneyAccountsManage))
		r.Use(authz.RequirePermission(authz.FinancialOperationsManage))
		r.Post("/api/v1/cash-transfers", transferHandler(service, logger))
	})
}

func accountUpdateHandler(service *Service, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		accountID, err := uuid.Parse(chi.URLParam(req, "accountId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		var input AccountUpdateCommand
		if err := httpx.DecodeJSON(w, req, &input); err != nil {
			return
		}
		if input.Name == nil && input.Type == nil && input.Currency == nil {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		p, _ := authz.PrincipalFrom(req.Context())
		receipt, err := service.UpdateAccount(req.Context(), p, accountID, input, requestAudit(req))
		writeLifecycleResult(w, req, receipt, err, http.StatusOK, logger)
	}
}

func accountOpeningHandler(service *Service, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		accountID, err := uuid.Parse(chi.URLParam(req, "accountId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		var input OpeningCommand
		if err := httpx.DecodeJSON(w, req, &input); err != nil {
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		p, _ := authz.PrincipalFrom(req.Context())
		receipt, err := service.CreateOpening(req.Context(), p, accountID, input, requestAudit(req))
		writeLifecycleResult(w, req, receipt, err, http.StatusCreated, logger)
	}
}

func accountLifecycleHandler(service *Service, logger *slog.Logger, archive bool) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		accountID, err := uuid.Parse(chi.URLParam(req, "accountId"))
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeNotFound)
			return
		}
		var input RevisionCommand
		if err := httpx.DecodeJSON(w, req, &input); err != nil {
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		p, _ := authz.PrincipalFrom(req.Context())
		meta := requestAudit(req)
		var receipt CommandReceipt
		if archive {
			receipt, err = service.ArchiveAccount(req.Context(), p, accountID, input, meta)
		} else {
			receipt, err = service.RestoreAccount(req.Context(), p, accountID, input, meta)
		}
		writeLifecycleResult(w, req, receipt, err, http.StatusOK, logger)
	}
}

func transferHandler(service *Service, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		var input TransferCommand
		if err := httpx.DecodeJSON(w, req, &input); err != nil {
			return
		}
		if service == nil {
			httpx.WriteProblem(w, req, httpx.CodeServiceUnavailable)
			return
		}
		p, _ := authz.PrincipalFrom(req.Context())
		receipt, err := service.CreateTransfer(req.Context(), p, input, requestAudit(req))
		writeLifecycleResult(w, req, receipt, err, http.StatusCreated, logger)
	}
}

func requestAudit(req *http.Request) audit.Entry {
	return audit.Entry{IP: httpx.ClientIPFrom(req.Context()), UserAgent: req.UserAgent()}
}

func writeLifecycleResult(w http.ResponseWriter, req *http.Request, receipt CommandReceipt, err error, status int, logger *slog.Logger) {
	if err != nil {
		var fields AccountFields
		switch {
		case errors.As(err, &fields):
			httpx.ValidationError(w, req, fields)
		case errors.Is(err, ErrAccountNameTaken):
			httpx.WriteProblem(w, req, httpx.CodeNameTaken)
		case errors.Is(err, ErrAccountInvalidState), errors.Is(err, ErrMovementInvalidState), errors.Is(err, ErrCommandConflict), errors.Is(err, ErrVoidInvalidState), errors.Is(err, ErrVoidBalanceRange):
			httpx.WriteProblem(w, req, httpx.CodeInvalidState)
		default:
			writeCashError(w, req, err, logger)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(receipt)
}

func historyFilterFrom(w http.ResponseWriter, req *http.Request) (HistoryFilter, bool) {
	query := req.URL.Query()
	keys := []string{"limit", "offset", "from", "to", "category_id", "party_id", "project_id", "status"}
	for _, key := range keys {
		if len(query[key]) > 1 {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return HistoryFilter{}, false
		}
	}
	filter := HistoryFilter{Status: query.Get("status")}
	var paginationErr error
	filter.Limit, filter.Offset, paginationErr = parsePagination(query)
	if paginationErr != nil {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return HistoryFilter{}, false
	}
	for key, target := range map[string]**time.Time{"from": &filter.From, "to": &filter.To} {
		if raw := query.Get(key); raw != "" {
			value, err := time.Parse("2006-01-02", raw)
			if err != nil {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return HistoryFilter{}, false
			}
			*target = &value
		}
	}
	for key, target := range map[string]**uuid.UUID{"category_id": &filter.CategoryID, "party_id": &filter.PartyID, "project_id": &filter.ProjectID} {
		if raw := query.Get(key); raw != "" {
			value, err := uuid.Parse(raw)
			if err != nil {
				httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
				return HistoryFilter{}, false
			}
			*target = &value
		}
	}
	if (filter.Limit != 0 && (filter.Limit < 1 || filter.Limit > maxOptionLimit)) || filter.Offset < 0 || filter.Offset > maxOptionOffset ||
		(filter.Status != "" && filter.Status != "all" && filter.Status != "active" && filter.Status != "voided") ||
		(filter.From != nil && filter.To != nil && filter.From.After(*filter.To)) {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return HistoryFilter{}, false
	}
	return filter, true
}

func panelFilterFrom(w http.ResponseWriter, req *http.Request) (PanelFilter, bool) {
	query := req.URL.Query()
	for _, key := range []string{"archived", "currency", "limit", "offset", "as_of"} {
		if len(query[key]) > 1 {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return PanelFilter{}, false
		}
	}
	filter := PanelFilter{}
	filter.Archived = query.Get("archived")
	if filter.Archived != "" && filter.Archived != "exclude" && filter.Archived != "include" && filter.Archived != "only" {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return PanelFilter{}, false
	}
	if raw := query.Get("currency"); raw != "" {
		if !validCurrency(raw) {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return PanelFilter{}, false
		}
		filter.Currency = Currency(raw)
	}
	var paginationErr error
	filter.Limit, filter.Offset, paginationErr = parsePagination(query)
	if paginationErr != nil {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return PanelFilter{}, false
	}
	if raw := query.Get("as_of"); raw != "" {
		date, err := time.Parse("2006-01-02", raw)
		if err != nil {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return PanelFilter{}, false
		}
		filter.AsOf = &date
	}
	if (filter.Limit != 0 && (filter.Limit < 1 || filter.Limit > maxOptionLimit)) || filter.Offset < 0 || filter.Offset > maxOptionOffset {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return PanelFilter{}, false
	}
	return filter, true
}

func optionFilterFrom(w http.ResponseWriter, req *http.Request) (OptionFilter, bool) {
	query := req.URL.Query()
	if len(query["currency"]) > 1 {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return OptionFilter{}, false
	}
	filter := OptionFilter{}
	if raw := query.Get("currency"); raw != "" {
		filter.Currency = Currency(raw)
		if !validCurrency(raw) {
			httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
			return OptionFilter{}, false
		}
	}
	var paginationErr error
	filter.Limit, filter.Offset, paginationErr = parsePagination(query)
	if paginationErr != nil {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return OptionFilter{}, false
	}
	if (filter.Limit != 0 && (filter.Limit < 1 || filter.Limit > maxOptionLimit)) || filter.Offset < 0 || filter.Offset > maxOptionOffset {
		httpx.WriteProblem(w, req, httpx.CodeMalformedRequest)
		return OptionFilter{}, false
	}
	return filter, true
}
