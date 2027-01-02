package quote

import (
	"net/mail"
	"net/url"
	"strings"
	"testing"
)

// T-005-B505 (005/FR-006, P-5, plan §8.2): the channels carry the message and the address whole, whatever they have: reserved characters,
// accents and line breaks are data and never another recipient, header or parameter. A missing channel is nil.
func TestShareChannelsAreEncoded(t *testing.T) {
	const link = "https://crm.example.test/api/v1/public/quotes/a/b/v1.c/pdf"
	hostile := "Ñandú & Hijos?subject=x&bcc=otro@example.test#+100%\r\nBcc: otro@example.test"
	for name, company := range map[string]string{"plain": "Aberturas SA", "hostile": hostile} {
		t.Run(name, func(t *testing.T) {
			number, address := "5491145678901", "a+b&c=d?e%f@example.test"
			message := shareMessage("presupuesto", "PR-0001", company, link)
			wa, email := whatsAppURL(&number, message), emailURL(&address, shareSubject("presupuesto", "PR-0001", company), message)
			if wa == nil || email == nil {
				t.Fatal("a channel is missing")
			}
			for _, raw := range []string{*wa, *email} {
				if strings.ContainsAny(raw, " \r\n\"<>+") || strings.Contains(strings.ToLower(raw), "%0d") || strings.Contains(strings.ToLower(raw), "%0a") {
					t.Errorf("not encoded, or with a line break: %q", raw)
				}
			}
			u, err := url.Parse(*wa)
			if err != nil || u.Scheme != "https" || u.Host != "wa.me" || u.Path != "/"+number || len(u.Query()) != 1 || u.Query().Get("text") != message || u.Fragment != "" {
				t.Errorf("WhatsApp = %q (%+v, %v)", *wa, u, err)
			}
			m, err := url.Parse(*email)
			if err != nil || m.Scheme != "mailto" {
				t.Fatalf("email = %q, %v", *email, err)
			}
			to, err := url.PathUnescape(m.Opaque)
			if err != nil || to != address {
				t.Errorf("recipient = %q, %v", to, err)
			}
			if _, err := mail.ParseAddress(to); err != nil {
				t.Errorf("recipient: %v", err)
			}
			if q := m.Query(); len(q) != 2 || q.Get("body") != message || !strings.Contains(q.Get("subject"), "PR-0001") {
				t.Errorf("headers = %v", q)
			}
			if !strings.HasSuffix(message, link) || !strings.HasPrefix(message, "Presupuesto PR-0001") {
				t.Errorf("message = %q", message)
			}
		})
	}
	if whatsAppURL(nil, "x") != nil || emailURL(nil, "x", "y") != nil {
		t.Error("a channel with nobody to write to")
	}
}
