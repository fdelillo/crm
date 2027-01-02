package quote

import (
	"context"
	"errors"
	"expvar"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/fdelillo/crm/internal/platform/db"
	"github.com/fdelillo/crm/internal/platform/httpx"
)

// downloadLimits bound the answer of a download instead of the write timeout of the server, which is for every other route and would cut a
// big PDF over a slow connection. stall is how long the client may take nothing, and total how long the whole download may take, whatever
// its pace: without it a client that takes a byte now and then would hold a connection of the store for ever.
type downloadLimits struct{ stall, total time.Duration }

// emittedDownload is for the PDF of an emitted quote. The largest one (MaxDocumentBytes, 15 MiB) arrives whole at 26 KiB/s or more.
// T-005-B601 (005/FR-014, plan §10, §13)
var emittedDownload = downloadLimits{stall: 30 * time.Second, total: 10 * time.Minute}

// downloadsInProgress is how many downloads hold a connection of the store now: with their own deadline they can last minutes.
var downloadsInProgress = expvar.NewInt("quote_document_downloads_in_progress")

const downloadChunk = 32 << 10

// copyDownload writes body to w and moves the write deadline of this answer, and only of this one, while the client takes it.
func copyDownload(w http.ResponseWriter, body io.Reader, limits downloadLimits) error {
	control := http.NewResponseController(w)
	end := time.Now().Add(limits.total)
	chunk := make([]byte, downloadChunk)
	for {
		n, readErr := body.Read(chunk)
		if n > 0 {
			deadline := time.Now().Add(limits.stall)
			if deadline.After(end) {
				deadline = end
			}
			if err := control.SetWriteDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
				return err
			}
			if _, err := w.Write(chunk[:n]); err != nil {
				return err
			}
		}
		switch {
		case errors.Is(readErr, io.EOF):
			return nil
		case readErr != nil:
			return readErr
		}
	}
}

func isDownloadTimeout(err error) bool {
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)
}

// serveDownload opens a document with the time its whole download has, so a store that stops answering does not hold it either, and gives
// it. open gets the context that bounds the reading.
func serveDownload(w http.ResponseWriter, req *http.Request, access string, logger *slog.Logger, open func(context.Context) (StoredPDF, error)) {
	ctx, cancel := context.WithTimeout(req.Context(), emittedDownload.total)
	defer cancel()
	pdf, err := open(ctx)
	if writeError(w, req, err, logger) {
		return
	}
	streamPDF(w, req, pdf, access, logger)
}

// streamPDF gives an emitted document whole: it has no ETag and ignores ranges and conditions, so every answer with bytes was authorized.
func streamPDF(w http.ResponseWriter, req *http.Request, pdf StoredPDF, access string, logger *slog.Logger) {
	downloadsInProgress.Add(1)
	defer downloadsInProgress.Add(-1)
	defer func() { _ = pdf.Body.Close() }()
	setPDFHeaders(w, pdf.Size, pdf.FileName)
	w.WriteHeader(http.StatusOK)
	err := copyDownload(w, pdf.Body, emittedDownload)
	switch {
	case err == nil:
		return
	case req.Context().Err() != nil:
		// The headers already went out; mark the existing request log as 499.
		httpx.WriteDBError(w, req, db.ErrCanceled, logger)
		return
	}
	// The client knows that the document is cut: it got fewer bytes than the answer said.
	outcome := "interrupted"
	if isDownloadTimeout(err) {
		outcome = "timed_out"
	}
	downloadsTotal.Add(access+"/"+outcome, 1)
	logger.WarnContext(req.Context(), "quote document stream failed", "event", "quote_document_stream_failed", "access", access, "outcome", outcome,
		"request_id", httpx.RequestIDFrom(req.Context()))
}
