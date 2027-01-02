package quote

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// slowClient reads an answer in pieces with a pause after each one, up to a number of pauses, over a connection that buffers little. It
// returns what arrived.
func slowClient(t *testing.T, url string, piece, pauses int, pause time.Duration) ([]byte, error) {
	t.Helper()
	client := &http.Client{Transport: &http.Transport{DialContext: smallWindow}}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	var got bytes.Buffer
	for {
		n, err := io.CopyN(&got, res.Body, int64(piece))
		if errors.Is(err, io.EOF) {
			return got.Bytes(), nil
		}
		if err != nil || n == 0 {
			return got.Bytes(), err
		}
		if pauses--; pauses >= 0 {
			time.Sleep(pause)
		}
	}
}

// T-005-B601 (005/US-3.3, FR-014, plan §10): a download goes on while its client takes bytes, past the write timeout of the server, and
// ends when the client takes none for a while or when the whole time is over, so nobody holds a connection for ever. What is cut never
// reads as a whole document, because the answer said its size.
func TestDownloadDeadlines(t *testing.T) {
	document := bytes.Repeat([]byte("%PDF-slow"), 8<<20/9)
	for name, c := range map[string]struct {
		limits downloadLimits
		piece  int
		pauses int
		pause  time.Duration
		whole  bool
	}{
		"slow, and past the timeout of the server": {downloadLimits{stall: 2 * time.Second, total: 30 * time.Second}, 1 << 20, 8, 100 * time.Millisecond, true},
		"takes nothing":            {downloadLimits{stall: 150 * time.Millisecond, total: 30 * time.Second}, 1 << 10, 1, time.Second, false},
		"takes a little, for ever": {downloadLimits{stall: 2 * time.Second, total: 400 * time.Millisecond}, 128 << 10, 60, 50 * time.Millisecond, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			done := make(chan error, 1)
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				setPDFHeaders(w, int64(len(document)), "PR-0001.pdf")
				done <- copyDownload(w, bytes.NewReader(document), c.limits)
			}))
			server.Config.WriteTimeout = 200 * time.Millisecond
			server.Config.ConnState = smallSendBuffer
			server.Start()
			defer server.Close()
			got, err := slowClient(t, server.URL, c.piece, c.pauses, c.pause)
			served := <-done
			if c.whole && (err != nil || served != nil || !bytes.Equal(got, document)) {
				t.Errorf("%d bytes of %d, client %v, server %v", len(got), len(document), err, served)
			}
			if !c.whole && (err == nil || !isDownloadTimeout(served) || len(got) >= len(document)) {
				t.Errorf("%d bytes of %d, client %v, server %v: want a cut download", len(got), len(document), err, served)
			}
		})
	}
}

// T-005-B601: a writer with no deadlines (the recorder of a test) still gets the whole document, and a store that fails in the middle is not
// a client that was too slow.
func TestDownloadWithoutDeadlinesAndWithAFailingStore(t *testing.T) {
	rec := httptest.NewRecorder()
	if err := copyDownload(rec, bytes.NewReader([]byte("%PDF")), emittedDownload); err != nil || rec.Body.String() != "%PDF" {
		t.Errorf("recorder = %q, %v", rec.Body.String(), err)
	}
	if err := copyDownload(httptest.NewRecorder(), io.MultiReader(bytes.NewReader([]byte("%P")), failingReader{}), emittedDownload); err == nil || isDownloadTimeout(err) {
		t.Errorf("failing store = %v", err)
	}
}

func smallWindow(ctx context.Context, network, address string) (net.Conn, error) {
	conn, err := (&net.Dialer{}).DialContext(ctx, network, address)
	if tcp, ok := conn.(*net.TCPConn); ok {
		_ = tcp.SetReadBuffer(64 << 10)
	}
	return conn, err
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// smallSendBuffer and smallWindow keep the kernel from hiding a slow client behind its buffers.
func smallSendBuffer(c net.Conn, state http.ConnState) {
	if tcp, ok := c.(*net.TCPConn); ok && state == http.StateNew {
		_ = tcp.SetWriteBuffer(64 << 10)
	}
}
