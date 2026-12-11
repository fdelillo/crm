//go:build integration

package project_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/testsupport/pgtest"
)

// memoryStorage is the object store of the tests that do not look at attachments: the port, with a map.
type memoryStorage struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func newMemoryStorage() *memoryStorage { return &memoryStorage{objects: map[string][]byte{}} }

func (s *memoryStorage) Put(_ context.Context, key string, r io.Reader, _ int64, _ string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = data
	return nil
}

func (s *memoryStorage) Get(_ context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.objects[key]
	if !ok {
		return nil, objectstore.ObjectInfo{}, objectstore.ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), objectstore.ObjectInfo{Size: int64(len(data))}, nil
}

func (s *memoryStorage) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

// faultStorage is a store that wraps a real one (the MinIO of the tests) and lets a test break one moment of the protocol that
// a normal network never breaks: a failure in the middle, a hook that runs right after a call, a reader that is held back. Every
// call that is not broken goes to the real store, so the compatibility with S3 is never proved against this fake.
type faultStorage struct {
	objectstore.ObjectStorage
	mu                  sync.Mutex
	puts, gets, deletes []string
	putErr, getErr      error
	deleteErr           error
	deleteFail          func(key string) error // a failure for some keys only
	beforePut, afterPut func(ctx context.Context, key string)
	beforeGet           func(ctx context.Context, key string)
	beforeDelete        func(ctx context.Context, key string)
	wrapGet             func(io.ReadCloser) io.ReadCloser
	openReaders         atomic.Int32
}

func (f *faultStorage) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	f.mu.Lock()
	f.puts = append(f.puts, key)
	err, before, after := f.putErr, f.beforePut, f.afterPut
	f.mu.Unlock()
	if before != nil {
		before(ctx, key)
	}
	if err != nil {
		return err
	}
	if err := f.ObjectStorage.Put(ctx, key, r, size, contentType); err != nil {
		return err
	}
	if after != nil {
		after(ctx, key)
	}
	return nil
}

func (f *faultStorage) Get(ctx context.Context, key string) (io.ReadCloser, objectstore.ObjectInfo, error) {
	f.mu.Lock()
	f.gets = append(f.gets, key)
	err, before, wrap := f.getErr, f.beforeGet, f.wrapGet
	f.mu.Unlock()
	if before != nil {
		before(ctx, key)
	}
	if err != nil {
		return nil, objectstore.ObjectInfo{}, err
	}
	body, info, err := f.ObjectStorage.Get(ctx, key)
	if err != nil {
		return nil, info, err
	}
	f.openReaders.Add(1)
	var out io.ReadCloser = &countedReader{ReadCloser: body, open: &f.openReaders}
	if wrap != nil {
		out = wrap(out)
	}
	return out, info, nil
}

func (f *faultStorage) Delete(ctx context.Context, key string) error {
	f.mu.Lock()
	f.deletes = append(f.deletes, key)
	err, before, failFor := f.deleteErr, f.beforeDelete, f.deleteFail
	f.mu.Unlock()
	if before != nil {
		before(ctx, key)
	}
	if err == nil && failFor != nil {
		err = failFor(key)
	}
	if err != nil {
		return err
	}
	return f.ObjectStorage.Delete(ctx, key)
}

// set changes a fault between two calls of a test, under the lock the calls read it with.
func (f *faultStorage) set(change func(*faultStorage)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(f)
}

func (f *faultStorage) putKeys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.puts...)
}
func (f *faultStorage) deleteKeys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.deletes...)
}
func (f *faultStorage) getCount() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.gets) }

// countedReader tells how many readers a test left open: a download closes the one of the store.
type countedReader struct {
	io.ReadCloser
	open   *atomic.Int32
	closed atomic.Bool
}

func (r *countedReader) Close() error {
	if r.closed.CompareAndSwap(false, true) {
		r.open.Add(-1)
	}
	return r.ReadCloser.Close()
}

// gatedReader gives the first bytes of a download and holds the rest until the test lets it go: a transfer that is in flight.
type gatedReader struct {
	io.ReadCloser
	first   int
	gate    chan struct{}
	started chan struct{}
	read    int
	once    sync.Once
}

func (r *gatedReader) Read(p []byte) (int, error) {
	if r.read >= r.first {
		r.once.Do(func() { close(r.started) })
		<-r.gate
	} else if remaining := r.first - r.read; len(p) > remaining {
		p = p[:remaining]
	}
	n, err := r.ReadCloser.Read(p)
	r.read += n
	return n, err
}

// lockedBuffer is a log destination that can be written from several goroutines and read by the test.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *lockedBuffer) logger() *slog.Logger { return slog.New(slog.NewTextHandler(b, nil)) }

// acquiredConnections is how many connections of the pool of the tests are in use right now: zero while a call to the store runs
// means no transaction is held open across it (004/NFR-002, DD-11).
func acquiredConnections(t *testing.T) int32 {
	t.Helper()
	return pgtest.AppPool(t).Stat().AcquiredConns()
}
