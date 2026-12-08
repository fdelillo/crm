package party

import (
	"strconv"
	"strings"
	"time"

	"github.com/fdelillo/crm/internal/authz"
	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/google/uuid"
)

type Kind string
type PayPeriod string

const (
	KindPerson      Kind      = "person"
	KindCompany     Kind      = "company"
	PeriodHour      PayPeriod = "hour"
	PeriodDay       PayPeriod = "day"
	PeriodWeek      PayPeriod = "week"
	PeriodFortnight PayPeriod = "fortnight"
	PeriodMonth     PayPeriod = "month"
)

type Money struct {
	AmountCents int64
	Currency    string
}

const MaxAmountCents int64 = 1<<53 - 1

type ReferencePay struct {
	Amount Money
	Period PayPeriod
}
type RoleAssignment struct {
	Role         Role
	ReferencePay *ReferencePay
}
type Phone struct {
	Number           string
	NormalizedNumber string
	Label            *string
}
type PhoneInput struct {
	Number string
	Label  *string
}
type Party struct {
	ID        uuid.UUID
	Name      string
	Kind      Kind
	TaxID     *string
	Phones    []Phone
	Email     *string
	Address   *string
	Notes     *string
	Roles     []RoleAssignment // only the roles the caller can see
	Archived  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
type Summary struct {
	ID           uuid.UUID
	Name         string
	Kind         Kind
	Roles        []Role
	PrimaryPhone *Phone
	Email        *string
	Archived     bool
}
type NewParty struct {
	Name                 string
	Kind                 Kind
	TaxID                *string
	Phones               []PhoneInput
	Email                *string
	Address              *string
	Notes                *string
	Roles                []Role
	EmployeeReferencePay *ReferencePay
}

func seePermission(r Role) authz.Permission {
	switch r {
	case RoleCustomer:
		return authz.CustomersManage
	case RoleSupplier:
		return authz.SuppliersViewContact
	case RoleEmployee, RolePartner:
		return authz.PartyFinancesManage
	default:
		return ""
	}
}
func managePermission(r Role) authz.Permission {
	switch r {
	case RoleCustomer:
		return authz.CustomersManage
	case RoleSupplier:
		return authz.SuppliersManageContact
	case RoleEmployee, RolePartner:
		return authz.PartyFinancesManage
	default:
		return ""
	}
}
func retirePermission(r Role) authz.Permission {
	switch r {
	case RoleCustomer:
		return authz.CustomersManage
	case RoleSupplier, RoleEmployee, RolePartner:
		return authz.PartyFinancesManage
	default:
		return ""
	}
}
func canSee(user authz.Role, r Role) bool {
	p := seePermission(r)
	return p != "" && authz.Can(user, p)
}
func canManage(user authz.Role, r Role) bool {
	p := managePermission(r)
	return p != "" && authz.Can(user, p)
}
func canRetire(user authz.Role, r Role) bool {
	p := retirePermission(r)
	return p != "" && authz.Can(user, p)
}

func numericQuery(q string) (string, bool) {
	digits := textsearch.Digits(q)
	if len(digits) < 3 {
		return "", false
	}
	for _, r := range q {
		if (r >= '0' && r <= '9') || strings.ContainsRune(" +-()./", r) {
			continue
		}
		return "", false
	}
	return digits, true
}

// normalizeNewParty validates and normalizes pure request values before persistence.
func normalizeNewParty(in NewParty) (NewParty, FieldErrors) {
	err := FieldErrors{}
	var code string
	in.Name, code = normalizeRequiredText(in.Name, 120)
	err.add("name", code)
	if in.Kind == "" {
		in.Kind = KindPerson
	}
	if in.Kind != KindPerson && in.Kind != KindCompany {
		err["kind"] = "invalid_value"
	}
	if in.TaxID != nil {
		value, c := normalizeTaxID(*in.TaxID)
		err.add("tax_id", c)
		if c == "" {
			if value == "" {
				in.TaxID = nil
			} else {
				in.TaxID = &value
			}
		}
	}
	phones, phoneErrs := normalizePhones(in.Phones)
	for k, v := range phoneErrs {
		err[k] = v
	}
	if phoneErrs == nil {
		in.Phones = make([]PhoneInput, len(phones))
		for i, p := range phones {
			in.Phones[i] = PhoneInput{Number: p.Number, Label: p.Label}
		}
	}
	if in.Email != nil {
		value, c := normalizeEmail(*in.Email)
		err.add("email", c)
		if c == "" {
			if value == "" {
				in.Email = nil
			} else {
				in.Email = &value
			}
		}
	}
	if len(in.Phones) == 0 && in.Email == nil {
		err["phones"] = "required"
	}
	if in.Address, code = normalizeOptionalText(deref(in.Address), 300); code != "" {
		err["address"] = code
	}
	if in.Notes, code = normalizeOptionalText(deref(in.Notes), 2000); code != "" {
		err["notes"] = code
	}
	if len(in.Roles) == 0 {
		err["roles"] = "required"
	}
	seen := map[Role]bool{}
	for i, r := range in.Roles {
		if r != RoleCustomer && r != RoleSupplier && r != RoleEmployee && r != RolePartner {
			err["roles."+strconv.Itoa(i)] = "invalid_value"
			continue
		}
		if seen[r] {
			err["roles."+strconv.Itoa(i)] = "invalid_value"
		}
		seen[r] = true
	}
	if in.EmployeeReferencePay != nil && !seen[RoleEmployee] {
		err["employee_reference_pay"] = "invalid_value"
	}
	if in.EmployeeReferencePay != nil {
		err.merge(validateReferencePay(*in.EmployeeReferencePay, "employee_reference_pay"))
	}
	if len(err) == 0 {
		return in, nil
	}
	return in, err
}

func validateReferencePay(pay ReferencePay, prefix string) FieldErrors {
	err := FieldErrors{}
	if pay.Amount.AmountCents < 0 || pay.Amount.AmountCents > MaxAmountCents {
		err[prefix+".amount.amount_cents"] = "invalid_value"
	}
	if pay.Amount.Currency == "" {
		err[prefix+".amount.currency"] = "required"
	} else if pay.Amount.Currency != "ARS" && pay.Amount.Currency != "USD" {
		err[prefix+".amount.currency"] = "invalid_value"
	}
	switch pay.Period {
	case PeriodHour, PeriodDay, PeriodWeek, PeriodFortnight, PeriodMonth:
	default:
		if pay.Period == "" {
			err[prefix+".period"] = "required"
		} else {
			err[prefix+".period"] = "invalid_value"
		}
	}
	return err
}

func (e FieldErrors) add(field, code string) {
	if code != "" {
		e[field] = code
	}
}
func (e FieldErrors) merge(other FieldErrors) {
	for field, code := range other {
		e[field] = code
	}
}
