//go:build integration

package tenant_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"testing/iotest"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/identity"
	"github.com/fdelillo/crm/internal/platform/audit"
	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/google/uuid"
)

// brandingStorage is a store whose reads a test can change: what it answers, or what happens just before it answers.
type brandingStorage struct {
	*logoStorage
	onGet func(key string) (io.ReadCloser, objectstore.ObjectInfo, error)
}

func (s *brandingStorage) Get(ctx context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	if hook := s.onGet; hook != nil {
		if body, info, err := hook(key); body != nil || err != nil {
			return body, info, err
		}
	}
	return s.logoStorage.Get(ctx, key)
}

// T-005-B401 (005/US-3.1, US-3.8, plan §4.3): what a document takes from its company. No logo is no logo; one that exists and cannot be
// read whole is an error the caller can tell, never a company without it; one that is replaced while it is read gives the new logo with
// the data of the company of that moment.
func TestBrandingDocument(t *testing.T) {
	_, _, runner := newRegistrationServices(t)
	storage := &brandingStorage{logoStorage: newLogoStorage()}
	svc := logoService(t, runner, audit.NewRecorder(), storage, io.Discard)
	admin := companyAdmin(t, svc)
	ctx := context.Background()

	got, err := svc.BrandingDocument(ctx, admin)
	if err != nil || got.Logo != nil || got.Company.Name == "" || got.Company.TaxID != nil || got.Location.String() != "America/Argentina/Buenos_Aires" {
		t.Fatalf("company with no logo = %+v, %v", got, err)
	}
	update := func(name, address string) {
		t.Helper()
		if _, err := svc.Update(ctx, admin, patch(t, `{"name":"`+name+`","address":"`+address+`","tax_id":"30-12345678-1","phone":"0351 555-0100","email":"ventas@example.test"}`),
			identity.RequestMeta{}); err != nil {
			t.Fatal(err)
		}
	}
	setLogo := func(data []byte) {
		t.Helper()
		if _, err := svc.SetLogo(ctx, admin, data, identity.RequestMeta{}); err != nil {
			t.Fatal(err)
		}
	}
	first, second := pngLogo(t, 30, 10, 0), jpegLogo(t, false)
	update("Aberturas", "Calle 1")
	setLogo(first)
	got, err = svc.BrandingDocument(ctx, admin)
	c := got.Company
	if err != nil || c.Name != "Aberturas" || *c.TaxID != "30123456781" || *c.Address != "Calle 1" || *c.Phone != "0351 555-0100" || *c.Email != "ventas@example.test" ||
		got.Logo == nil || got.Logo.ContentType != "image/png" || !bytes.Equal(got.Logo.Data, first) {
		t.Fatalf("company with its logo = %+v, %v", got, err)
	}

	// The logo is replaced, and the company renamed, between the read of the company and the one of the object.
	storage.onGet = func(string) (io.ReadCloser, objectstore.ObjectInfo, error) {
		storage.onGet = nil
		update("Aberturas Ñandú", "Calle 2")
		setLogo(second)
		return nil, objectstore.ObjectInfo{}, nil
	}
	got, err = svc.BrandingDocument(ctx, admin)
	if err != nil || got.Company.Name != "Aberturas Ñandú" || got.Logo == nil || got.Logo.ContentType != "image/jpeg" || !bytes.Equal(got.Logo.Data, second) {
		t.Fatalf("logo replaced while it was read = %+v, %v", got.Company, err)
	}
	storage.onGet = func(string) (io.ReadCloser, objectstore.ObjectInfo, error) {
		storage.onGet = nil
		if err := svc.RemoveLogo(ctx, admin, identity.RequestMeta{}); err != nil {
			t.Fatal(err)
		}
		return nil, objectstore.ObjectInfo{}, nil
	}
	if got, err = svc.BrandingDocument(ctx, admin); err != nil || got.Logo != nil {
		t.Fatalf("logo removed while it was read = %+v, %v", got.Logo, err)
	}

	setLogo(first)
	for name, c := range map[string]struct {
		get  func(string) (io.ReadCloser, objectstore.ObjectInfo, error)
		want error
	}{
		"storage down": {func(string) (io.ReadCloser, objectstore.ObjectInfo, error) {
			return nil, objectstore.ObjectInfo{}, objectstore.ErrUnavailable
		}, objectstore.ErrUnavailable},
		"object missing": {func(string) (io.ReadCloser, objectstore.ObjectInfo, error) {
			return nil, objectstore.ObjectInfo{}, objectstore.ErrNotFound
		}, objectstore.ErrNotFound},
		"read cut by an error": {func(string) (io.ReadCloser, objectstore.ObjectInfo, error) {
			return io.NopCloser(io.MultiReader(bytes.NewReader(first[:20]), iotest.ErrReader(errors.New("test: connection reset")))), objectstore.ObjectInfo{Size: int64(len(first))}, nil
		}, objectstore.ErrUnavailable},
		"read that ends early": {func(string) (io.ReadCloser, objectstore.ObjectInfo, error) {
			return io.NopCloser(bytes.NewReader(first[:20])), objectstore.ObjectInfo{Size: int64(len(first))}, nil
		}, objectstore.ErrUnavailable},
	} {
		storage.onGet = c.get
		if got, err := svc.BrandingDocument(ctx, admin); !errors.Is(err, c.want) || got.Logo != nil || got.Company.Name != "" {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	storage.onGet = nil
	if _, err := svc.BrandingDocument(ctx, authz.Principal{TenantID: uuid.New(), Role: authz.RoleAdmin}); err == nil {
		t.Error("a company that does not exist has an identity")
	}
}
