package party

import (
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/platform/textsearch"
)

func normalizePhone(raw string) (number, normalized, fieldCode string) {
	number = strings.TrimSpace(raw)
	if number == "" {
		return "", "", "required"
	}
	if utf8.RuneCountInString(raw) > 30 {
		return "", "", "too_long"
	}
	plus := strings.HasPrefix(number, "+")
	var b strings.Builder
	for i, r := range number {
		if r >= '0' && r <= '9' {
			b.WriteByte(byte(r))
			continue
		}
		if r == '+' && plus && i == 0 {
			continue
		}
		switch r {
		case ' ', '-', '.', '(', ')': // only the space character separates; no slash (user decisions 2026-12-08)
		default:
			return "", "", "invalid_format"
		}
	}
	digits := b.String()
	if len(digits) < 6 || len(digits) > 15 {
		return "", "", "invalid_format"
	}
	if plus {
		digits = "+" + digits
	}
	return number, digits, ""
}

func phoneMatchKey(normalized string) string {
	d := textsearch.Digits(normalized)
	if len(d) > 8 {
		return d[len(d)-8:]
	}
	return d
}

func (p Phone) WhatsAppNumber() (string, bool) {
	d := textsearch.Digits(p.NormalizedNumber)
	if len(d) < 8 {
		return "", false
	}
	if strings.HasPrefix(p.NormalizedNumber, "+") {
		if len(d) <= 15 {
			return d, true
		}
		return "", false
	}
	switch {
	case len(d) == 10:
		return "549" + d, true
	case len(d) == 11 && strings.HasPrefix(d, "0"):
		return "549" + d[1:], true
	case len(d) == 12 && strings.HasPrefix(d, "54"):
		return "549" + d[2:], true
	case len(d) == 13 && strings.HasPrefix(d, "549"):
		return d, true
	default:
		return "", false
	}
}

func normalizeTaxID(raw string) (string, string) {
	if utf8.RuneCountInString(raw) > 20 {
		return "", "too_long"
	}
	if strings.TrimSpace(raw) == "" {
		return "", ""
	}
	for _, r := range raw {
		switch {
		case r >= '0' && r <= '9', r == ' ', r == '.', r == '-':
		default:
			return "", "invalid_format"
		}
	}
	d := textsearch.Digits(raw)
	switch len(d) {
	case 7, 8, 11:
		return d, ""
	default:
		return "", "invalid_format"
	}
}

func documentKey(taxID string) string {
	if len(taxID) == 11 {
		return taxID[2:10]
	}
	if len(taxID) == 7 {
		return "0" + taxID
	}
	return taxID
}

func normalizeEmail(raw string) (string, string) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", ""
	}
	if utf8.RuneCountInString(value) > 254 {
		return "", "too_long"
	}
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value || strings.ContainsAny(value, " \t\r\n\x00") {
		return "", "invalid_format"
	}
	return strings.ToLower(value), ""
}

func normalizeRequiredText(value string, max int) (string, string) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", "required"
	}
	if !utf8.ValidString(value) || strings.ContainsRune(value, '\x00') {
		return "", "invalid_value"
	}
	if utf8.RuneCountInString(value) > max {
		return "", "too_long"
	}
	return trimmed, ""
}
func normalizeOptionalText(value string, max int) (*string, string) {
	if strings.TrimSpace(value) == "" {
		return nil, ""
	}
	text, code := normalizeRequiredText(value, max)
	if code != "" {
		return nil, code
	}
	return &text, ""
}

func normalizePhones(inputs []PhoneInput) ([]Phone, FieldErrors) {
	if len(inputs) > 5 {
		return nil, FieldErrors{"phones": "too_long"}
	}
	phones := make([]Phone, 0, len(inputs))
	seen := map[string]bool{}
	errs := FieldErrors{}
	for i, in := range inputs {
		label, labelCode := normalizeOptionalText(deref(in.Label), 30)
		if labelCode != "" {
			errs[fmtField("phones", i, "label")] = labelCode
		}
		_, normalized, code := normalizePhone(in.Number)
		if code != "" {
			errs[fmtField("phones", i, "number")] = code
			continue
		}
		if seen[normalized] {
			errs[fmtField("phones", i, "number")] = "invalid_value"
		}
		seen[normalized] = true
		phones = append(phones, Phone{Number: strings.TrimSpace(in.Number), NormalizedNumber: normalized, Label: label})
	}
	if len(errs) > 0 {
		return nil, errs
	}
	return phones, nil
}
func fmtField(root string, index int, field string) string {
	return root + "." + strconv.Itoa(index) + "." + field
}
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
