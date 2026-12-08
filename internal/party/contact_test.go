package party

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// T-003-B301 (003/INV-12, 003/DD-7): exact phone forms and duplicate warning keys are distinct rules.
// T-003-B401 (003/DD-7, user decision 2026-12-08): inside a number only the space character separates; a tab or
// another blank is invalid_format, while blanks at the ends are trimmed like any text.
// T-003-B401 (003/DD-7, user decision 2026-12-08, contract 0.1.2): a slash is not accepted inside a number either.
func TestPhoneNormalization(t *testing.T) {
	for _, tt := range []struct{ raw, number, exact, code string }{
		{" 011 15 4567-8901 ", "011 15 4567-8901", "0111545678901", ""}, {"+54 9 11 4567-8901", "+54 9 11 4567-8901", "+5491145678901", ""}, {"(11) 4567.8901", "(11) 4567.8901", "1145678901", ""}, {"11/4567-8901", "", "", "invalid_format"}, {"/1145678901", "", "", "invalid_format"}, {"+54 11/4567-8901", "", "", "invalid_format"},
		{"123456", "123456", "123456", ""}, {"+123 456", "+123 456", "+123456", ""}, {"45-67890", "45-67890", "4567890", ""}, {"", "", "", "required"}, {"   ", "", "", "required"}, {strings.Repeat(" ", 31), "", "", "required"}, {"12345", "", "", "invalid_format"}, {"1234567890123456", "", "", "invalid_format"}, {"11-4567-89O1", "", "", "invalid_format"}, {"11 4567 8901 int 5", "", "", "invalid_format"}, {"++54 11 4567", "", "", "invalid_format"}, {"11\t4567-8901", "", "", "invalid_format"}, {"11 4567-8901\n", "11 4567-8901", "1145678901", ""}, {"11\n4567-8901", "", "", "invalid_format"}, {"11\u00a04567-8901", "", "", "invalid_format"}, {"+54\t9 11 4567-8901", "", "", "invalid_format"}, {"54+11 4567", "", "", "invalid_format"}, {strings.Repeat("1", 31), "", "", "too_long"}, {" " + strings.Repeat("1", 15) + strings.Repeat("-", 15), "", "", "too_long"},
	} {
		n, exact, code := normalizePhone(tt.raw)
		if n != tt.number || exact != tt.exact || code != tt.code {
			t.Errorf("normalizePhone(%q)=(%q,%q,%q), want (%q,%q,%q)", tt.raw, n, exact, code, tt.number, tt.exact, tt.code)
		}
	}
	for _, tt := range []struct{ in, want string }{{"0111545678901", "45678901"}, {"+5491145678901", "45678901"}, {"1145678901", "45678901"}, {"123456", "123456"}, {"+1234567", "1234567"}, {"12345678", "12345678"}} {
		if got := phoneMatchKey(tt.in); got != tt.want {
			t.Errorf("phoneMatchKey(%q)=%q want %q", tt.in, got, tt.want)
		}
	}
}

// T-003-B301 (003/DD-7): WhatsApp conversion follows the explicit country-code rules and rejects ambiguity.
func TestWhatsAppNumber(t *testing.T) {
	whatsAppPattern := regexp.MustCompile(`^[0-9]{8,15}$`)
	for _, tt := range []struct {
		in, want string
		ok       bool
	}{{"+123456", "", false}, {"+1234567", "", false}, {"123456", "", false}, {"4567890", "", false}, {"+12345678", "12345678", true}, {"+54 9 11 4567-8901", "5491145678901", true}, {"+1 (555) 010-0000", "15550100000", true}, {"11 4567-8901", "5491145678901", true}, {"011 4567-8901", "5491145678901", true}, {"54 11 4567-8901", "5491145678901", true}, {"549 11 4567-8901", "5491145678901", true}, {"011 15 4567-8901", "", false}, {"4567-8901", "", false}, {"0800 333 4444", "5498003334444", true}} {
		n, exact, code := normalizePhone(tt.in)
		if code != "" {
			t.Fatalf("invalid test phone %q: %s", tt.in, code)
		}
		got, ok := (Phone{Number: n, NormalizedNumber: exact}).WhatsAppNumber()
		if got != tt.want || ok != tt.ok {
			t.Errorf("WhatsAppNumber(%q)=(%q,%v), want (%q,%v)", tt.in, got, ok, tt.want, tt.ok)
		}
		if ok && (len(got) < 8 || len(got) > 15) {
			t.Errorf("invalid wa.me length %q", got)
		}
		if ok && !whatsAppPattern.MatchString(got) {
			t.Errorf("WhatsAppNumber(%q)=%q does not match contract pattern", tt.in, got)
		}
	}
}

// T-003-B301 (003/INV-2, 003/INV-8, 003/INV-12, 003/DD-7, 003/DD-10, 003/DD-11): field rules return stable paths and codes.
func TestPartyFieldRules(t *testing.T) {
	if got, code := normalizeTaxID("20-12345678-6"); got != "20123456786" || code != "" {
		t.Errorf("tax id=(%q,%q)", got, code)
	}
	for _, tc := range []struct{ in, want string }{
		{"20.123.456.786", "20123456786"}, {" 12.345.678 ", "12345678"}, {"1234567", "1234567"}, {"20-12345678-0", "20123456780"}, {"", ""},
	} {
		if got, code := normalizeTaxID(tc.in); got != tc.want || code != "" {
			t.Errorf("normalizeTaxID(%q)=(%q,%s), want (%q,)", tc.in, got, code, tc.want)
		}
	}
	for _, in := range []string{"123456", "123456789", "1234567890", "20-1234X678-6"} {
		if _, code := normalizeTaxID(in); code != "invalid_format" {
			t.Errorf("normalizeTaxID(%q) code %s", in, code)
		}
	}
	if _, code := normalizeTaxID(strings.Repeat("1", 21)); code != "too_long" {
		t.Errorf("long tax id code %s", code)
	}
	if got, code := normalizeTaxID("  "); got != "" || code != "" {
		t.Errorf("empty tax=(%q,%q)", got, code)
	}
	for in, want := range map[string]string{"1234567": "01234567", "12345678": "12345678", "20123456786": "12345678"} {
		if got := documentKey(in); got != want {
			t.Errorf("documentKey(%q)=%q want %q", in, got, want)
		}
	}
	if got, code := normalizeEmail(" Juan@Example.TEST "); got != "juan@example.test" || code != "" {
		t.Errorf("email=(%q,%q)", got, code)
	}
	if got, code := normalizeEmail(" JOÃO@Example.test "); got != "joão@example.test" || code != "" {
		t.Errorf("unicode email=(%q,%q)", got, code)
	}
	for _, in := range []string{"juan", "juan@", "@example.test"} {
		if _, code := normalizeEmail(in); code != "invalid_format" {
			t.Errorf("email %q code=%q", in, code)
		}
	}
	if _, code := normalizeEmail(strings.Repeat("a", 255)); code != "too_long" {
		t.Errorf("long email code=%q", code)
	}
	if got, code := normalizeRequiredText("  ", 120); got != "" || code != "required" {
		t.Errorf("required whitespace=(%q,%q)", got, code)
	}
	if got, code := normalizeRequiredText("  Juan  ", 120); got != "Juan" || code != "" {
		t.Errorf("required text=(%q,%q)", got, code)
	}
	if got, code := normalizeRequiredText("A\x00B", 120); got != "" || code != "invalid_value" {
		t.Errorf("NUL text=(%q,%q)", got, code)
	}
	if got, code := normalizeRequiredText(strings.Repeat("ñ", 121), 120); got != "" || code != "too_long" {
		t.Errorf("long text=(%q,%q)", got, code)
	}
	for _, tc := range []struct {
		name string
		max  int
		set  func(*NewParty, string)
	}{
		{"name", 120, func(in *NewParty, value string) { in.Name = value }},
		{"address", 300, func(in *NewParty, value string) { in.Address = ptr(value) }},
		{"notes", 2000, func(in *NewParty, value string) { in.Notes = ptr(value) }},
	} {
		atLimit := NewParty{Name: "Valid", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}}
		tc.set(&atLimit, strings.Repeat("x", tc.max))
		if _, errs := normalizeNewParty(atLimit); len(errs) != 0 {
			t.Errorf("normalizeNewParty at %s limit errors=%v", tc.name, errs)
		}
		overLimit := NewParty{Name: "Valid", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}}
		tc.set(&overLimit, strings.Repeat("x", tc.max+1))
		_, errs := normalizeNewParty(overLimit)
		if errs[tc.name] != "too_long" {
			t.Errorf("normalizeNewParty overlong %s errors=%v", tc.name, errs)
		}
		// The length is measured on what was received, before trimming (as T-002-B301, DD-43 (2) of 001).
		padded := NewParty{Name: "Valid", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}}
		tc.set(&padded, "Obra"+strings.Repeat(" ", tc.max))
		if _, errs := normalizeNewParty(padded); errs[tc.name] != "too_long" {
			t.Errorf("normalizeNewParty %s with trailing spaces errors=%v", tc.name, errs)
		}
		// The limit counts characters, not bytes.
		multibyte := NewParty{Name: "Valid", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}}
		tc.set(&multibyte, strings.Repeat("ñ", tc.max))
		if _, errs := normalizeNewParty(multibyte); len(errs) != 0 {
			t.Errorf("normalizeNewParty %s of %d ñ errors=%v", tc.name, tc.max, errs)
		}
	}
	if _, errs := normalizeNewParty(NewParty{Name: "A", Kind: KindCompany, Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}}); len(errs) != 0 {
		t.Errorf("company kind rejected: %v", errs)
	}
	if _, errs := normalizeNewParty(NewParty{Name: "A", Kind: Kind("Person"), Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}}); !reflect.DeepEqual(errs, FieldErrors{"kind": "invalid_value"}) {
		t.Errorf("capitalized kind errors=%v", errs)
	}
	if got, code := normalizeOptionalText("  ", 300); got != nil || code != "" {
		t.Errorf("optional whitespace=(%v,%q)", got, code)
	}
	validPhone := "11 4567-8901"
	if _, errs := normalizePhones([]PhoneInput{{Number: validPhone}, {Number: "(11) 4567 8901"}}); !reflect.DeepEqual(errs, FieldErrors{"phones.1.number": "invalid_value"}) {
		t.Errorf("duplicate exact phone errors=%v", errs)
	}
	if _, errs := normalizePhones(make([]PhoneInput, 6)); !reflect.DeepEqual(errs, FieldErrors{"phones": "too_long"}) {
		t.Errorf("six phones errors=%v", errs)
	}
	if got, errs := normalizePhones([]PhoneInput{{Number: "+1 212 555 0199"}, {Number: "+44 20 2555 0199"}}); errs != nil || len(got) != 2 {
		t.Errorf("distinct phones with shared match key rejected: %v, %v", got, errs)
	}
	if _, errs := normalizePhones([]PhoneInput{{Number: validPhone}, {Number: "011 4567-8901"}}); errs != nil {
		t.Errorf("distinct exact forms rejected: %v", errs)
	}
	if _, errs := normalizePhones([]PhoneInput{{Number: validPhone, Label: ptr(" ")}}); errs != nil {
		t.Errorf("blank label should be omitted: %v", errs)
	}
	if _, errs := normalizePhones([]PhoneInput{{Number: validPhone, Label: ptr(strings.Repeat("x", 31))}}); !reflect.DeepEqual(errs, FieldErrors{"phones.0.label": "too_long"}) {
		t.Errorf("long label errors=%v", errs)
	}
	if _, errs := normalizePhones([]PhoneInput{{Number: validPhone, Label: ptr("x\x00")}}); !reflect.DeepEqual(errs, FieldErrors{"phones.0.label": "invalid_value"}) {
		t.Errorf("NUL label errors=%v", errs)
	}
	if _, errs := normalizePhones([]PhoneInput{{Number: "bad", Label: ptr(strings.Repeat("x", 31))}}); !reflect.DeepEqual(errs, FieldErrors{"phones.0.number": "invalid_format", "phones.0.label": "too_long"}) {
		t.Errorf("simultaneous invalid phone and label errors=%v", errs)
	}
	for _, tc := range []struct {
		input NewParty
		want  FieldErrors
	}{
		{NewParty{}, FieldErrors{"name": "required", "phones": "required", "roles": "required"}},
		{NewParty{Name: "A", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer, RoleCustomer}}, FieldErrors{"roles.1": "invalid_value"}},
		{NewParty{Name: "A", Phones: []PhoneInput{{Number: validPhone}}, Roles: []Role{Role("owner")}}, FieldErrors{"roles.0": "invalid_value"}},
		{NewParty{Name: "A", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}, EmployeeReferencePay: &ReferencePay{}}, FieldErrors{"employee_reference_pay": "invalid_value", "employee_reference_pay.amount.currency": "required", "employee_reference_pay.period": "required"}},
		{NewParty{Name: "A", Email: ptr("x@y.test"), Roles: []Role{RoleEmployee}, EmployeeReferencePay: &ReferencePay{Amount: Money{2500000, "ARS"}, Period: PeriodDay}}, nil},
	} {
		_, got := normalizeNewParty(tc.input)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("normalizeNewParty(%+v) errors=%#v want %#v", tc.input, got, tc.want)
		}
	}
	if _, errs := normalizeNewParty(NewParty{Name: "A", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}, EmployeeReferencePay: &ReferencePay{Amount: Money{-1, "ars"}, Period: "year"}}); !reflect.DeepEqual(errs, FieldErrors{"employee_reference_pay": "invalid_value", "employee_reference_pay.amount.amount_cents": "invalid_value", "employee_reference_pay.amount.currency": "invalid_value", "employee_reference_pay.period": "invalid_value"}) {
		t.Errorf("reference pay validation errors=%v", errs)
	}
	for _, cents := range []int64{-1, 9007199254740992} {
		input := NewParty{Name: "A", Email: ptr("x@y.test"), Roles: []Role{RoleEmployee}, EmployeeReferencePay: &ReferencePay{Amount: Money{cents, "ARS"}, Period: PeriodDay}}
		_, errs := normalizeNewParty(input)
		if errs["employee_reference_pay.amount.amount_cents"] != "invalid_value" {
			t.Errorf("amount_cents=%d errors=%v", cents, errs)
		}
	}
	for _, cents := range []int64{0, 9007199254740991} {
		input := NewParty{Name: "A", Email: ptr("x@y.test"), Roles: []Role{RoleEmployee}, EmployeeReferencePay: &ReferencePay{Amount: Money{cents, "ARS"}, Period: PeriodDay}}
		if _, errs := normalizeNewParty(input); len(errs) != 0 {
			t.Errorf("valid amount_cents=%d errors=%v", cents, errs)
		}
	}
	complete := NewParty{Name: "  Completo  ", Email: ptr(" USER@Example.TEST "), TaxID: ptr("20-12345678-6"), Phones: []PhoneInput{{Number: " 011 15 4567-8901 ", Label: ptr(" Celular ")}}, Roles: []Role{RoleCustomer}}
	got, errs := normalizeNewParty(complete)
	if len(errs) != 0 || got.Name != "Completo" || deref(got.Email) != "user@example.test" || got.TaxID == nil || *got.TaxID != "20123456786" || len(got.Phones) != 1 || got.Phones[0].Number != "011 15 4567-8901" || got.Phones[0].Label == nil || *got.Phones[0].Label != "Celular" {
		t.Errorf("normalizeNewParty full output=(%+v,%v)", got, errs)
	}
	_, exact, code := normalizePhone(got.Phones[0].Number)
	if code != "" || exact != "0111545678901" {
		t.Errorf("normalized phone form=(%q,%q)", exact, code)
	}
	for _, tc := range []NewParty{
		{Name: "Email only", Email: ptr("x@y.test"), Roles: []Role{RoleCustomer}},
		{Name: "Phone only", Phones: []PhoneInput{{Number: validPhone}}, Roles: []Role{RoleCustomer}},
	} {
		if _, errs := normalizeNewParty(tc); len(errs) != 0 {
			t.Errorf("single contact should be valid (%+v): %v", tc, errs)
		}
	}
	if got, code := normalizeEmail(strings.Repeat("a", 255)); got != "" || code != "too_long" {
		t.Errorf("long email=(%q,%q)", got, code)
	}
}

func ptr(s string) *string { return &s }
