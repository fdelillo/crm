package cash

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"context"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type failingCostRows struct {
	remaining int
	err       error
}

func (r *failingCostRows) Next() bool {
	if r.remaining == 0 {
		return false
	}
	r.remaining--
	return true
}

func (r *failingCostRows) Scan(dest ...any) error {
	if len(dest) != 2 {
		return errors.New("unexpected scan shape")
	}
	*dest[0].(*uuid.UUID) = uuid.New()
	*dest[1].(*string) = "10"
	return nil
}

func (r *failingCostRows) Err() error { return r.err }
func (r *failingCostRows) Close()     {}

// T-006-B203 (C8): a transient cursor failure stays an unavailable DB error for the HTTP layer.
func TestReadActiveProjectCostsMapsCursorFailure(t *testing.T) {
	want := &pgconn.PgError{Code: "57014", Message: "statement timeout"}
	rows := &failingCostRows{remaining: 1, err: want}
	_, err := readActiveProjectCosts(rows)
	if !errors.Is(err, db.ErrUnavailable) {
		t.Fatalf("cursor error = %v; want db.ErrUnavailable", err)
	}
	recorder := httptest.NewRecorder()
	writeCashError(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/cash-expenses", nil).WithContext(context.Background()), err, slog.Default())
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("cursor HTTP status = %d; want 503", recorder.Code)
	}
}
