// Package crm holds what belongs to the whole repository and travels inside the binary.
package crm

import (
	_ "embed"
	"strings"

	"github.com/fdelillo/crm/internal/platform/notosans"
)

//go:embed THIRD_PARTY_NOTICES.md
var thirdPartyNotices string

// Notices are the notices of the third parties whose work the binary carries to write PDFs, each with its whole license:
// THIRD_PARTY_NOTICES.md followed by the license of the fonts. `crm licenses` prints them, so they go wherever the binary goes
// (ADR-040).
func Notices() string {
	return strings.TrimSpace(thirdPartyNotices) + "\n\n## Noto Sans\n\n```text\n" + strings.TrimSpace(notosans.License()) + "\n```\n"
}
