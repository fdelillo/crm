package tenant

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/platform/references"
	"github.com/fdelillo/crm/internal/tenant/store"
)

// BrandingDocument is the identity of the company for a document: its public data, its time zone and the content of its logo. It reads
// the company in a short transaction of its own, which ends before the storage is called, so no connection waits for the network.
//
// A company with no logo has a nil Logo. A logo that exists and cannot be read is always an error, objectstore.ErrNotFound or
// objectstore.ErrUnavailable, never a document without it. When the logo was replaced while it was being read, the company is read once
// more and its data and its logo are the new ones (005/plan §4.3).
// T-005-B402 (005/FR-005, plan §8.2)
func (s *Service) BrandingDocument(ctx context.Context, p authz.Principal) (references.DocumentBranding, error) {
	for attempt := 0; ; attempt++ {
		row, err := s.readTenant(ctx, p)
		if err != nil {
			return references.DocumentBranding{}, err
		}
		loc, err := time.LoadLocation(row.Timezone)
		if err != nil {
			return references.DocumentBranding{}, fmt.Errorf("tenant: load the time zone of the company: %w", err)
		}
		company := tenantFrom(row)
		out := references.DocumentBranding{Company: references.DocumentContact{Name: company.Name, TaxID: company.TaxID, Address: company.Address,
			Phone: company.Phone, Email: company.Email}, Location: loc}
		if !row.LogoObjectKey.Valid {
			return out, nil
		}
		data, err := s.readLogoObject(ctx, row.LogoObjectKey.String)
		if err == nil {
			out.Logo = &references.DocumentLogo{ContentType: row.LogoContentType.String, Data: data}
			return out, nil
		}
		if attempt > 0 || !errors.Is(err, objectstore.ErrNotFound) {
			return references.DocumentBranding{}, fmt.Errorf("tenant: logo of the document: %w", err)
		}
	}
}

func (s *Service) readTenant(ctx context.Context, p authz.Principal) (store.AppTenant, error) {
	var row store.AppTenant
	err := s.runner.InTenantTx(ctx, p.TenantID, func(ctx context.Context, tx db.Tx) error {
		var err error
		row, err = store.New(tx).GetTenant(ctx, p.TenantID)
		return db.MapError(err)
	})
	return row, err
}

// readLogoObject reads a whole logo. One that arrives cut, or that is larger than what a logo can be, was not read.
func (s *Service) readLogoObject(ctx context.Context, key string) ([]byte, error) {
	body, info, err := s.storage.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	data, err := io.ReadAll(io.LimitReader(body, LogoMaxBytes+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: read logo: %w", objectstore.ErrUnavailable, err)
	}
	if len(data) > LogoMaxBytes || int64(len(data)) != info.Size {
		return nil, fmt.Errorf("%w: the logo has %d bytes and its object says %d", objectstore.ErrUnavailable, len(data), info.Size)
	}
	return data, nil
}
