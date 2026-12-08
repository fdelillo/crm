package party

import (
	"testing"

	"github.com/fdelillo/crm/internal/authz"
)

// T-003-B301 (003/INV-6, 003/DD-5): role capabilities follow the approved permission matrix.
func TestRolePermissions(t *testing.T) {
	tests := []struct {
		role             Role
		seePermission    authz.Permission
		managePermission authz.Permission
		retirePermission authz.Permission
	}{
		{RoleCustomer, authz.CustomersManage, authz.CustomersManage, authz.CustomersManage},
		{RoleSupplier, authz.SuppliersViewContact, authz.SuppliersManageContact, authz.PartyFinancesManage},
		{RoleEmployee, authz.PartyFinancesManage, authz.PartyFinancesManage, authz.PartyFinancesManage},
		{RolePartner, authz.PartyFinancesManage, authz.PartyFinancesManage, authz.PartyFinancesManage},
		{Role(""), "", "", ""},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			if got := seePermission(tt.role); got != tt.seePermission {
				t.Errorf("seePermission=%q want %q", got, tt.seePermission)
			}
			if got := managePermission(tt.role); got != tt.managePermission {
				t.Errorf("managePermission=%q want %q", got, tt.managePermission)
			}
			if got := retirePermission(tt.role); got != tt.retirePermission {
				t.Errorf("retirePermission=%q want %q", got, tt.retirePermission)
			}
		})
	}
}

// T-003-B301 (003/INV-6, 003/DD-5): the Operator sees and manages customers and suppliers but only
// retires customers; the Administrator can do everything; an unknown user role or party role gets nothing.
func TestRoleCapabilitiesByUserRole(t *testing.T) {
	tests := []struct {
		role                Role
		see, manage, retire bool
	}{
		{RoleCustomer, true, true, true},
		{RoleSupplier, true, true, false},
		{RoleEmployee, false, false, false},
		{RolePartner, false, false, false},
		{Role("unknown"), false, false, false},
	}
	for _, tt := range tests {
		t.Run(string(tt.role), func(t *testing.T) {
			if got := canSee(authz.RoleOperator, tt.role); got != tt.see {
				t.Errorf("operator canSee=%v want %v", got, tt.see)
			}
			if got := canManage(authz.RoleOperator, tt.role); got != tt.manage {
				t.Errorf("operator canManage=%v want %v", got, tt.manage)
			}
			if got := canRetire(authz.RoleOperator, tt.role); got != tt.retire {
				t.Errorf("operator canRetire=%v want %v", got, tt.retire)
			}
			for _, user := range []authz.Role{authz.RoleAdmin, authz.Role("unknown")} {
				want := user == authz.RoleAdmin && tt.role != Role("unknown")
				if canSee(user, tt.role) != want || canManage(user, tt.role) != want || canRetire(user, tt.role) != want {
					t.Errorf("capabilities of %q should all be %v", user, want)
				}
			}
		})
	}
}

// T-003-B301 (003/DD-6): numeric terms require at least three digits and otherwise only separators.
func TestNumericQuery(t *testing.T) {
	for _, tt := range []struct {
		in, want string
		ok       bool
	}{{"4567", "4567", true}, {"11 4567-8901", "1145678901", true}, {"(011) 4567", "0114567", true}, {"20-12345678-6", "20123456786", true}, {"+54 911", "54911", true}, {"45", "", false}, {"calle 123", "", false}, {"juan", "", false}} {
		got, ok := numericQuery(tt.in)
		if got != tt.want || ok != tt.ok {
			t.Errorf("numericQuery(%q)=(%q,%v), want (%q,%v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}
