package settings

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"

	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/clock"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/settings/store"
	"github.com/google/uuid"
)

// Sentinels of the use cases. http.go maps each one to its status and code (plan 9.3).
var (
	ErrNotFound              = errors.New("settings: not found")                          // 404, also for another company or a deleted row
	ErrNameTaken             = errors.New("settings: name taken")                         // 409 name_taken
	ErrPipelineRule          = errors.New("settings: pipeline rule violated")             // 409 invalid_state
	ErrSystemCategory        = errors.New("settings: system category cannot be archived") // 409 invalid_state
	ErrSystemCategoryMissing = errors.New("settings: required system category is missing")
	ErrMalformedChanges      = errors.New("settings: malformed changes") // 400 malformed_request
	// ErrStageInUse: a project is in the stage right now, so it cannot be retired or change its type (004/DD-3, 409 invalid_state).
	ErrStageInUse = errors.New("settings: stage in use by a project")
	// ErrTenantSettingsMissing: the company has no tenant_settings row, 002/INV-1 is broken (500 internal and the
	// settings_row_missing log). It wraps neither db.ErrNotFound nor ErrNotFound (002/DD-19).
	ErrTenantSettingsMissing = errors.New("settings: tenant settings row missing")
)

// FieldErrors maps a request field to a stable contract code. It never includes submitted values.
type FieldErrors map[string]string

func (FieldErrors) Error() string { return "settings: invalid fields" }

// RequestMeta is declared here so settings does not depend on identity for a type (DD-1).
type RequestMeta struct {
	IP        netip.Addr
	UserAgent string
}

// Service runs the use cases of the company configuration.
// T-002-B205 (DD-1): skeleton; the use cases arrive with their own tasks.
type Service struct {
	runner db.TxRunner
	audit  audit.Recorder
	usage  StageUsage
	clock  clock.Clock
	logger *slog.Logger
}

// StageUsage is the port to the projects (004): whether any of them, archived or not, is in a stage right now. It runs in
// the caller's transaction, after the lock of the pipeline, and takes no lock of its own. Settings declares it and project
// implements it, so settings never imports project (004/DD-3, EXIST-3).
type StageUsage interface {
	HasCurrentProjects(ctx context.Context, tx db.Tx, tenantID, stageID uuid.UUID) (bool, error)
}

// NewService panics on a nil dependency, like tenant.NewService.
func NewService(runner db.TxRunner, recorder audit.Recorder, usage StageUsage, c clock.Clock, logger *slog.Logger) *Service {
	if runner == nil || recorder == nil || usage == nil || c == nil || logger == nil {
		panic("settings: invalid service dependencies")
	}
	return &Service{runner: runner, audit: recorder, usage: usage, clock: c, logger: logger}
}

// lockTenantSettings takes the lock of the company's settings row, the first statement of every write that
// serializes on it (002/DD-5, DD-10). It is the one place that turns "no row" into ErrTenantSettingsMissing
// (002/INV-1, DD-19): the sentinel does not wrap db.ErrNotFound, so no layer reads it as a 404. Any other
// error is classified by db.MapError.
func lockTenantSettings(ctx context.Context, q *store.Queries, tenantID uuid.UUID) error {
	if _, err := q.LockTenantSettings(ctx, tenantID); err != nil {
		mapped := db.MapError(err)
		if errors.Is(mapped, db.ErrNotFound) {
			return ErrTenantSettingsMissing
		}
		return fmt.Errorf("settings: lock tenant settings: %w", mapped)
	}
	return nil
}

// readTenantSettings reads the company's settings row. Like lockTenantSettings it turns "no row" into
// ErrTenantSettingsMissing and nothing else (T-002-B702, 002/DD-19); the writes call it after the lock.
func readTenantSettings(ctx context.Context, q *store.Queries, tenantID uuid.UUID) (store.AppTenantSetting, error) {
	row, err := q.GetTenantSettings(ctx, tenantID)
	if err != nil {
		mapped := db.MapError(err)
		if errors.Is(mapped, db.ErrNotFound) {
			return store.AppTenantSetting{}, ErrTenantSettingsMissing
		}
		return store.AppTenantSetting{}, fmt.Errorf("settings: read tenant settings: %w", mapped)
	}
	return row, nil
}
