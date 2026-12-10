package httpx

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fdelillo/crm/internal/platform/db"
)

// T-004-B608 (004 plan §12.1; 001 plan §9.2): ClientCanceled is a read-only view of the mark that Logging turns into the 499 line.
// Outside Logging there is no mark to read, a request without the mark is not canceled, a database cancellation while the client
// is gone is, and one while the client is alive is an internal 503 and is not.
func TestClientCanceled(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil))
	run := func(t *testing.T, cancelContext, mark, withLogging bool) bool {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if cancelContext {
			cancel()
		}
		var got bool
		var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if mark {
				WriteDBError(w, r, db.ErrCanceled, logger)
			}
			got = ClientCanceled(r)
		})
		if withLogging {
			h = Logging(logger)(h)
		}
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/x", nil))
		return got
	}
	for _, tc := range []struct {
		name                         string
		cancelContext, mark, logging bool
		want                         bool
	}{
		{"outside Logging, even with the client gone", true, true, false, false},
		{"inside Logging without a mark", false, false, true, false},
		{"inside Logging, client gone, without a mark", true, false, true, false},
		{"canceled database operation with the client gone", true, true, true, true},
		{"canceled database operation with the client alive is an internal 503", false, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(t, tc.cancelContext, tc.mark, tc.logging); got != tc.want {
				t.Errorf("ClientCanceled = %v, want %v", got, tc.want)
			}
		})
	}
}
