package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestLedgerRoutesRequireAuthentication(t *testing.T) {
	router := chi.NewRouter()
	RegisterLedgerRoutes(router, nil, nil, nil)
	for _, path := range []string{
		"/api/v1/parties/00000000-0000-0000-0000-000000000001/ledgers/customer",
		"/api/v1/parties/00000000-0000-0000-0000-000000000001/ledgers/customer/entries",
		"/api/v1/parties/00000000-0000-0000-0000-000000000001/ledgers/customer/openings",
	} {
		method := http.MethodGet
		if path[len(path)-8:] == "openings" {
			method = http.MethodPost
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
		if recorder.Code != http.StatusUnauthorized {
			t.Errorf("%s %s status=%d, want 401", method, path, recorder.Code)
		}
	}
}
