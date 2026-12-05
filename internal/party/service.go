package party

import (
	"errors"
	"log/slog"
	"net/netip"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
)

var (
	ErrNotFound         = errors.New("party: not found")
	ErrLastRole         = errors.New("party: cannot remove last role")
	ErrMalformedChanges = errors.New("party: malformed changes")
)

type FieldErrors map[string]string

func (FieldErrors) Error() string { return "party: invalid fields" }

type RequestMeta struct {
	IP        netip.Addr
	UserAgent string
}

type Service struct {
	runner   db.TxRunner
	audit    audit.Recorder
	balances RoleBalances
	clock    clock.Clock
	logger   *slog.Logger
}

// NewService wires third-party operations; every dependency is required even while routes are staged.
func NewService(runner db.TxRunner, recorder audit.Recorder, balances RoleBalances, c clock.Clock, logger *slog.Logger) *Service {
	if runner == nil || recorder == nil || balances == nil || c == nil || logger == nil {
		panic("party: invalid service dependencies")
	}
	return &Service{runner: runner, audit: recorder, balances: balances, clock: c, logger: logger}
}
