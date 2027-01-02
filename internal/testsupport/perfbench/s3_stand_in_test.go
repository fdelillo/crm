//go:build bench

package perfbench_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/testsupport/s3test"
)

const (
	realStore    = "minio"       // the image of ADR-011, as the integration tests start it
	standInStore = "s3-stand-in" // an HTTP server of this process that writes and syncs each object to disk
)

// benchStore is the object store of a measurement and its name. It is MinIO. PERFBENCH_STORE=s3-stand-in replaces it where its image cannot be
// downloaded: the client of production talks HTTP to it and each object is synced to disk, but it is not the store of production, so what
// is measured with it never closes a criterion.
func benchStore(t *testing.T) (objectstore.ObjectStorage, string) {
	t.Helper()
	switch v := os.Getenv("PERFBENCH_STORE"); v {
	case "", realStore:
		return s3test.New(t), realStore
	case standInStore:
		server := httptest.NewServer(standIn{dir: t.TempDir()})
		t.Cleanup(server.Close)
		store, err := objectstore.NewS3(objectstore.S3Config{Endpoint: strings.TrimPrefix(server.URL, "http://"), Bucket: "bench", AccessKey: "bench", SecretKey: "bench-not-a-secret"})
		if err != nil {
			t.Fatal(err)
		}
		return store, standInStore
	default:
		t.Fatalf("PERFBENCH_STORE=%q, want %s or %s", v, realStore, standInStore)
		return nil, ""
	}
}

// standIn answers the calls the adapter of production makes: the location of the bucket and PUT, HEAD, GET and DELETE of an object.
type standIn struct{ dir string }

func (s standIn) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if _, location := req.URL.Query()["location"]; location {
		_, _ = io.WriteString(w, `<LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/">us-east-1</LocationConstraint>`)
		return
	}
	sum := md5.Sum([]byte(req.URL.Path))
	path := filepath.Join(s.dir, hex.EncodeToString(sum[:]))
	switch req.Method {
	case http.MethodPut:
		data, err := objectBody(req)
		if err == nil {
			err = writeSynced(path, data)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		digest := md5.Sum(data)
		w.Header().Set("ETag", `"`+hex.EncodeToString(digest[:])+`"`)
	case http.MethodGet, http.MethodHead:
		f, err := os.Open(path)
		if err != nil {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `<Error><Code>NoSuchKey</Code></Error>`)
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
		w.Header().Set("Content-Type", "application/octet-stream")
		http.ServeContent(w, req, "", info.ModTime(), f)
	case http.MethodDelete:
		_ = os.Remove(path)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func writeSynced(path string, data []byte) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if syncErr := f.Sync(); err == nil {
		err = syncErr
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// objectBody is the object of a PUT: without TLS the client signs it in chunks, "<size in hex>;chunk-signature=…\r\n<bytes>\r\n".
func objectBody(req *http.Request) ([]byte, error) {
	if !strings.HasPrefix(req.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
		return io.ReadAll(req.Body)
	}
	var out bytes.Buffer
	r := bufio.NewReader(req.Body)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		size, err := strconv.ParseInt(strings.TrimSpace(strings.SplitN(line, ";", 2)[0]), 16, 64)
		if err != nil {
			return nil, fmt.Errorf("chunk size: %w", err)
		}
		if size == 0 {
			_, err := io.Copy(io.Discard, r)
			return out.Bytes(), err
		}
		if _, err := io.CopyN(&out, r, size); err != nil {
			return nil, err
		}
		if _, err := r.Discard(2); err != nil {
			return nil, err
		}
	}
}

// T-005-B603: the stand-in keeps the bytes the client of production gives it, and answers as the store does for what is not there.
func TestStandInStoreKeepsTheObjects(t *testing.T) {
	t.Setenv("PERFBENCH_STORE", standInStore)
	store, name := benchStore(t)
	data, ctx := bytes.Repeat([]byte("0123456789abcdef"), 20000), context.Background()
	if err := store.Put(ctx, "a/b.pdf", bytes.NewReader(data), int64(len(data)), "application/pdf"); err != nil {
		t.Fatal(err)
	}
	body, info, err := store.Get(ctx, "a/b.pdf")
	if err != nil || info.Size != int64(len(data)) || name != standInStore {
		t.Fatalf("%+v, %v", info, err)
	}
	got, err := io.ReadAll(body)
	_ = body.Close()
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("%d bytes, %v", len(got), err)
	}
	if err := store.Delete(ctx, "a/b.pdf"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Get(ctx, "a/b.pdf"); err == nil {
		t.Fatal("a deleted object is there")
	}
}
