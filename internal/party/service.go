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
	// ErrNotFound maps to 404 when the party does not exist, belongs to another tenant, or is not visible.
	ErrNotFound = errors.New("party: not found")
	// ErrLastRole maps to 409 invalid_state when removing the only active role.
	ErrLastRole = errors.New("party: last active role")
	// ErrMalformedChanges maps to 400 malformed_request when a patch has an invalid structure.
	ErrMalformedChanges = errors.New("party: malformed changes")
	// ErrRoleInUse maps to 409 invalid_state when the customer role has a project that is not archived (004/DD-5).
	ErrRoleInUse = errors.New("party: customer role in use by a project")
)

// FieldErrors maps field paths to contract error codes without retaining submitted values.
type FieldErrors map[string]string

func (FieldErrors) Error() string { return "party: invalid fields" }

// RequestMeta contains request attributes used for audit records.
type RequestMeta struct {
	IP        netip.Addr
	UserAgent string
}

type Service struct {
	runner   db.TxRunner
	audit    audit.Recorder
	balances RoleBalances
	usage    RoleUsage
	clock    clock.Clock
	logger   *slog.Logger
}

// NewService wires third-party operations; every dependency is required even while routes are staged.
func NewService(runner db.TxRunner, recorder audit.Recorder, balances RoleBalances, usage RoleUsage, c clock.Clock, logger *slog.Logger) *Service {
	if runner == nil || recorder == nil || balances == nil || usage == nil || c == nil || logger == nil {
		panic("party: invalid service dependencies")
	}
	return &Service{runner: runner, audit: recorder, balances: balances, usage: usage, clock: c, logger: logger}
}

// SetRoleBalances installs the 007 ledger after the party reader has been created; the
// ledger uses party as its reference lock provider while party delegates balance checks back.
func (s *Service) SetRoleBalances(balances RoleBalances) {
	if s == nil || balances == nil {
		panic("party: invalid role balances provider")
	}
	s.balances = balances
}
