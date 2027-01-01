package pdf

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// cleanText prepares a text of the user for the page. The text is data: nothing in it is a mark-up, a link or an instruction. It
// composes the accents (a font draws ñ, not n and a tilde), keeps the line breaks in one form, turns the other spaces into a plain one
// and drops what has no drawing at all (control and format characters).
func cleanText(s string) string {
	s = norm.NFC.String(strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n").Replace(s))
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n', r == '\u00a0':
			return r
		case r == '\t', unicode.Is(unicode.Zs, r):
			return ' '
		case unicode.Is(unicode.Cc, r), unicode.Is(unicode.Cf, r), r >= '\ufe00' && r <= '\ufe0f':
			return -1
		}
		return r
	}, s)
}

// wrap splits a clean text in lines that are at most width wide, by its line breaks and then by its spaces. A word that does not fit in
// a line of its own is split between characters. Only the spaces where a line is broken are left out.
func wrap(s string, width float64, measure func(string) float64) []string {
	var lines []string
	for _, paragraph := range strings.Split(s, "\n") {
		lines = append(lines, wrapParagraph(paragraph, width, measure)...)
	}
	return lines
}

func wrapParagraph(s string, width float64, measure func(string) float64) []string {
	var lines []string
	line, lineWidth := "", 0.0
	for _, word := range strings.SplitAfter(s, " ") {
		solid := strings.TrimRight(word, " ")
		if line != "" && lineWidth+measure(solid) > width {
			if kept := strings.TrimRight(line, " "); kept != "" {
				lines = append(lines, kept)
			}
			line, lineWidth = "", 0
		}
		for measure(solid) > width {
			n := fitting(solid, width, measure)
			lines = append(lines, solid[:n])
			solid, word = solid[n:], word[n:]
		}
		line += word
		lineWidth += measure(word)
	}
	if line == "" && len(lines) > 0 {
		return lines
	}
	return append(lines, strings.TrimRight(line, " "))
}

// fitting is how many bytes of s fit in width, at least one character.
func fitting(s string, width float64, measure func(string) float64) int {
	total := 0.0
	for i, r := range s {
		total += measure(string(r))
		if total > width && i > 0 {
			return i
		}
	}
	return len(s)
}
