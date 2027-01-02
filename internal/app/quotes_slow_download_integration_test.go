//go:build integration

package app_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/app"
	"github.com/fdelillo/crm/internal/platform/config"
	"github.com/fdelillo/crm/internal/quote"
)

// largestDocument is a renderer that gives a document of exactly the largest size, which no test content reaches.
type largestDocument struct{}

func (largestDocument) Render(context.Context, quote.DocumentSnapshot) (quote.RenderedPDF, error) {
	data := bytes.Repeat([]byte("0123456789abcdef"), quote.MaxDocumentBytes/16)
	copy(data, "%PDF-1.7\n")
	return quote.RenderedPDF{Data: data, Pages: 1}, nil
}

// takeSlowly reads a body a piece at a time, with a pause after each one, and says how much arrived and how it ended.
func takeSlowly(body io.Reader, piece int, pause time.Duration) ([]byte, error) {
	var got bytes.Buffer
	for {
		_, err := io.CopyN(&got, body, int64(piece))
		if errors.Is(err, io.EOF) {
			return got.Bytes(), nil
		}
		if err != nil {
			return got.Bytes(), err
		}
		time.Sleep(pause)
	}
}

// T-005-B601 (005/FR-014, plan §10, §13; review of PR #178): through the server of production, by HTTP/1.1 and by HTTP/2, a client that
// takes longer than the write timeout of the server gets the whole document of 15 MiB, by the public link and with a session. The timeout
// of the other routes is the one it was: the preview of the same bytes, at the same pace, is cut, also on a connection that gave a
// download before. Only the write timeout is shorter than in production, so that the test does not last half a minute.
func TestQuotesHTTPSlowDownloadArrivesWhole(t *testing.T) {
	const writeTimeout, piece, pause = 400 * time.Millisecond, 1 << 20, 100 * time.Millisecond
	a := newQuotesAPI(t, nil, func(d *quote.Deps) { d.Renderer = largestDocument{} })
	sent, draft := createQuoteAs(t, a.f, a.f.A, "Propuesta"), createQuoteAs(t, a.f, a.f.A, "Borrador")
	sendQuoteAs(t, a.f, a.f.A, sent)
	writeContent(t, a.f, a.f.A, draft)
	want := emittedPDF(t, a.f, a.f.A, sent.ID)
	if len(want) != quote.MaxDocumentBytes {
		t.Fatalf("document of %d bytes", len(want))
	}
	private, public := "/api/v1/quotes/"+sent.ID.String()+"/pdf", publicPathAs(t, a.f, a.f.A, sent.ID)
	for proto, http2 := range map[string]bool{"HTTP/1.1": false, "HTTP/2.0": true} {
		t.Run(proto, func(t *testing.T) {
			srv, err := app.NewServer(config.Config{}, a.h)
			if err != nil {
				t.Fatal(err)
			}
			if srv.WriteTimeout != 30*time.Second {
				t.Fatalf("the write timeout of the server is %s, want the 30s of every other route", srv.WriteTimeout)
			}
			srv.WriteTimeout = writeTimeout
			ts := httptest.NewUnstartedServer(nil)
			ts.Config, ts.EnableHTTP2 = srv, http2
			ts.StartTLS()
			defer ts.Close()
			client := ts.Client()
			do := func(method, path, body string, cookie *http.Cookie) ([]byte, time.Duration, error) {
				t.Helper()
				req, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				if body != "" {
					req.Header.Set("Content-Type", "application/json")
				}
				if cookie != nil {
					req.AddCookie(cookie)
				}
				started := time.Now()
				resp, err := client.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				if resp.StatusCode != 200 || resp.Proto != proto || resp.ContentLength != int64(len(want)) {
					t.Fatalf("%s: %s %d with %d bytes", path[:20], resp.Proto, resp.StatusCode, resp.ContentLength)
				}
				got, err := takeSlowly(resp.Body, piece, pause)
				return got, time.Since(started), err
			}
			session := a.f.A.Users["operator"].Cookie
			for name, d := range map[string]struct {
				path   string
				cookie *http.Cookie
			}{"public": {public, nil}, "private": {private, session}} {
				got, took, err := do("GET", d.path, "", d.cookie)
				if err != nil || !bytes.Equal(got, want) || took < 2*writeTimeout {
					t.Errorf("%s: %d of %d bytes in %s, %v", name, len(got), len(want), took, err)
				}
			}
			got, _, err := do("POST", "/api/v1/quotes/"+draft.ID.String()+"/preview", `{"expected_revision":2}`, session)
			if err == nil && len(got) == len(want) {
				t.Error("another route got the time of the downloads")
			}
		})
	}
}
