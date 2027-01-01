// Package notosans embeds the Noto Sans fonts of the documents the backend generates. Every module that writes a PDF uses these files:
// nothing is read from the machine or downloaded at run time (ADR-040, ADR-047). Their origin, version and digests are in README.md and
// their license, the SIL Open Font License 1.1, in OFL.txt.
package notosans

import _ "embed"

var (
	//go:embed NotoSans-Regular.ttf
	regular []byte
	//go:embed NotoSans-Bold.ttf
	bold []byte
	//go:embed OFL.txt
	license string
)

// Regular is NotoSans-Regular.ttf. The caller must not modify it.
func Regular() []byte { return regular }

// Bold is NotoSans-Bold.ttf. The caller must not modify it.
func Bold() []byte { return bold }

// License is the text of the license of the fonts. A binary only carries it if it uses this function: crm does, in `crm licenses`.
func License() string { return license }
