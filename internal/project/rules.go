package project

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fdelillo/crm/internal/platform/textsearch"
	"github.com/google/uuid"
)

const (
	maxNameRunes        = 120
	maxAddressRunes     = 300
	maxDescriptionRunes = 2000
	commandHashVersion  = "project.create.v1"
)

// normalizedProject is a creation after the validation of its fields.
type normalizedProject struct {
	RequestID             uuid.UUID
	Name                  string
	CustomerID            uuid.UUID
	Currency              string
	Address               *string
	EstimatedDeliveryDate *string
	Description           *string
}

// normalizeNewProject validates and normalizes the fields of a creation. Lengths are measured before trimming; an optional
// text that is empty after trimming is absent; every problem comes back at once as FieldErrors with the contract's paths.
// T-004-B102 (004/FR-001, FR-014)
func normalizeNewProject(in NewProject) (normalizedProject, FieldErrors) {
	fields := FieldErrors{}
	out := normalizedProject{RequestID: in.RequestID, CustomerID: in.CustomerID, Currency: in.Currency}
	if name, code := requiredText(in.Name, maxNameRunes); code != "" {
		fields["name"] = code
	} else {
		out.Name = name
	}
	if in.CustomerID == uuid.Nil {
		fields["customer_id"] = "required"
	}
	if in.Currency != "ARS" && in.Currency != "USD" {
		fields["currency"] = "invalid_value"
	}
	if text, code := optionalText(in.Address, maxAddressRunes); code != "" {
		fields["address"] = code
	} else {
		out.Address = text
	}
	if text, code := optionalText(in.Description, maxDescriptionRunes); code != "" {
		fields["description"] = code
	} else {
		out.Description = text
	}
	if in.EstimatedDeliveryDate != nil {
		// time.Parse with this layout rejects a month 13, a 30th of February and any time of day.
		if day, err := time.Parse(time.DateOnly, *in.EstimatedDeliveryDate); err != nil || day.Format(time.DateOnly) != *in.EstimatedDeliveryDate {
			fields["estimated_delivery_date"] = "invalid_format"
		} else {
			out.EstimatedDeliveryDate = in.EstimatedDeliveryDate
		}
	}
	if len(fields) > 0 {
		return normalizedProject{}, fields
	}
	return out, nil
}

func requiredText(value string, max int) (string, string) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "", "required"
	}
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return "", "invalid_value"
	}
	if utf8.RuneCountInString(value) > max {
		return "", "too_long"
	}
	return trimmed, ""
}

func optionalText(value *string, max int) (*string, string) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, ""
	}
	text, code := requiredText(*value, max)
	if code != "" {
		return nil, code
	}
	return &text, ""
}

// commandHash is the SHA-256 (hex) of the typed, normalized representation of a creation, with the company and the actor:
// the same request_id with another actor or another content must not look like a replay. Each field is written with its
// length (and absent texts with a marker), so no two commands share a representation.
// T-004-B102 (004/DD-4)
func commandHash(tenantID, actorID uuid.UUID, in normalizedProject) string {
	h := sha256.New()
	field := func(s string) { writeHashField(h, s) }
	optional := func(s *string) {
		if s == nil {
			h.Write([]byte{0})
			return
		}
		h.Write([]byte{1})
		field(*s)
	}
	field(commandHashVersion)
	field(tenantID.String())
	field(actorID.String())
	field(in.RequestID.String())
	field(in.Name)
	field(in.CustomerID.String())
	field(in.Currency)
	optional(in.Address)
	optional(in.EstimatedDeliveryDate)
	optional(in.Description)
	return hex.EncodeToString(h.Sum(nil))
}

// writeHashField writes a text with its length in front, so no two sequences of fields share a representation.
func writeHashField(h io.Writer, s string) {
	var n [8]byte
	binary.BigEndian.PutUint64(n[:], uint64(len(s)))
	_, _ = h.Write(n[:])
	_, _ = h.Write([]byte(s))
}

// searchTerm is what a list query asks for after normalization.
type searchTerm struct {
	Has       bool
	Pattern   string // LIKE pattern over the folded name and address
	HasNumber bool
	Number    int64
}

var numberTerm = regexp.MustCompile(`^(?:p-?)?([0-9]{1,16})$`)

// parseSearchTerm folds the term and tells whether it can also be a project number (P-0001, p1, 1, 0001).
// T-004-B102 (004/FR-007, DD-7)
func parseSearchTerm(q string) searchTerm {
	folded := textsearch.Fold(q)
	if folded == "" {
		return searchTerm{}
	}
	term := searchTerm{Has: true, Pattern: "%" + textsearch.EscapeLike(folded) + "%"}
	if m := numberTerm.FindStringSubmatch(folded); m != nil {
		if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			term.HasNumber, term.Number = true, n
		}
	}
	return term
}

// formatNumber is the number of a project as it is shown: P-0001, and it keeps growing past four digits.
// T-004-B102 (004/FR-008)
func formatNumber(n int64) string {
	digits := strconv.FormatInt(n, 10)
	return "P-" + strings.Repeat("0", max(0, 4-len(digits))) + digits
}

const (
	maxReasonRunes   = 2000
	maxRevisionValue = maxProjectNumber // revisions share the safe-integer ceiling of the numbers
)

// normalizedChanges is a correction after the validation of its fields: absent members stay nil or unset.
type normalizedChanges struct {
	Name                  *string
	CustomerID            *uuid.UUID
	Currency              *string
	Reason                *string
	Address               Patch[*string]
	EstimatedDeliveryDate Patch[*string]
	Description           Patch[*string]
}

// hasEditableField says whether the correction names anything besides the revision. A reason counts: with no currency
// change behind it, it is answered as the 422 it is and not as an empty correction.
func (ch ProjectChanges) hasEditableField() bool {
	return ch.Name != nil || ch.CustomerID != nil || ch.Currency != nil || ch.CurrencyChangeReason != nil ||
		ch.Address.Set || ch.EstimatedDeliveryDate.Set || ch.Description.Set
}

// normalizeChanges validates and normalizes the fields of a correction with the rules of the creation: lengths measured before
// trimming, an optional text that is empty after trimming is a clear, every problem comes back at once with the contract's
// paths. What depends on the stored project (whether a reason is needed) is decided later, under the lock.
// T-004-B201 (004/FR-001, FR-014)
func normalizeChanges(ch ProjectChanges) (normalizedChanges, FieldErrors) {
	fields := FieldErrors{}
	out := normalizedChanges{CustomerID: ch.CustomerID, Currency: ch.Currency}
	if ch.ExpectedRevision < 1 || ch.ExpectedRevision > maxRevisionValue {
		fields["expected_revision"] = "invalid_value"
	}
	if ch.Name != nil {
		if name, code := requiredText(*ch.Name, maxNameRunes); code != "" {
			fields["name"] = code
		} else {
			out.Name = &name
		}
	}
	if ch.CustomerID != nil && *ch.CustomerID == uuid.Nil {
		fields["customer_id"] = "invalid_value"
	}
	if ch.Currency != nil && *ch.Currency != "ARS" && *ch.Currency != "USD" {
		fields["currency"] = "invalid_value"
	}
	if ch.CurrencyChangeReason != nil {
		if reason, code := requiredText(*ch.CurrencyChangeReason, maxReasonRunes); code != "" {
			fields["currency_change_reason"] = code
		} else {
			out.Reason = &reason
		}
	}
	for _, f := range []struct {
		name  string
		in    Patch[*string]
		max   int
		into  *Patch[*string]
		isDay bool
	}{
		{"address", ch.Address, maxAddressRunes, &out.Address, false},
		{"description", ch.Description, maxDescriptionRunes, &out.Description, false},
		{"estimated_delivery_date", ch.EstimatedDeliveryDate, 0, &out.EstimatedDeliveryDate, true},
	} {
		if !f.in.Set {
			continue
		}
		f.into.Set = true
		switch {
		case f.in.Value == nil:
		case f.isDay:
			if day, err := time.Parse(time.DateOnly, *f.in.Value); err != nil || day.Format(time.DateOnly) != *f.in.Value {
				fields[f.name] = "invalid_format"
			} else {
				f.into.Value = f.in.Value
			}
		default:
			if text, code := optionalText(f.in.Value, f.max); code != "" {
				fields[f.name] = code
			} else {
				f.into.Value = text
			}
		}
	}
	if len(fields) > 0 {
		return normalizedChanges{}, fields
	}
	return out, nil
}

// sameText compares two optional texts by value.
func sameText(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
