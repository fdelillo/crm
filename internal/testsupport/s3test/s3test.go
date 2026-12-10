// Package s3test starts a real S3-compatible store (the MinIO image of ADR-011) for the integration tests that prove the
// protocol of a module with the object store. One container serves the whole test binary; every call to New gets a bucket of
// its own, so tests never see each other's objects.
package s3test

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/fdelillo/crm/internal/platform/objectstore"
	"github.com/fdelillo/crm/internal/testsupport/containers"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	accessKey       = "minio_test"
	secretKey       = "minio_test_secret"
	startupDeadline = 3 * time.Minute
)

type server struct {
	container testcontainers.Container
	endpoint  string
	admin     *minio.Client
}

var (
	once    sync.Once
	current *server
	failure error
)

// Main is for TestMain after pgtest.Main: it removes the container if a test started it. Without it the testcontainers reaper
// removes the container when the process ends.
func Main(code int) int {
	if current != nil {
		_ = testcontainers.TerminateContainer(current.container, testcontainers.StopTimeout(0))
	}
	return code
}

// New is the real object store, on a bucket that only the caller uses. Like the database, it fails t (never skips) when Docker
// cannot start the store: an integration test never passes silently without it (ADR-012).
func New(t testing.TB) objectstore.ObjectStorage {
	t.Helper()
	once.Do(func() { current, failure = start() })
	if failure != nil {
		t.Fatalf("s3test: Docker is required to run integration tests (make test-int) and MinIO could not start: %v", failure)
	}
	bucket := "t-" + uuid.NewString()
	if err := current.admin.MakeBucket(context.Background(), bucket, minio.MakeBucketOptions{}); err != nil {
		t.Fatalf("s3test: making the bucket: %v", err)
	}
	store, err := objectstore.NewS3(objectstore.S3Config{Endpoint: current.endpoint, Bucket: bucket, AccessKey: accessKey, SecretKey: secretKey})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// Unreachable is the same adapter pointed at a port nobody listens on: every call is objectstore.ErrUnavailable, as in an
// outage of the store.
func Unreachable(t testing.TB) objectstore.ObjectStorage {
	t.Helper()
	store, err := objectstore.NewS3(objectstore.S3Config{Endpoint: "127.0.0.1:1", Bucket: "absent", AccessKey: accessKey, SecretKey: secretKey})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func start() (*server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), startupDeadline)
	defer cancel()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        containers.MinIO,
			Env:          map[string]string{"MINIO_ROOT_USER": accessKey, "MINIO_ROOT_PASSWORD": secretKey},
			ExposedPorts: []string{"9000/tcp"},
			WaitingFor:   wait.ForHTTP("/minio/health/ready").WithPort("9000/tcp"),
			Cmd:          []string{"server", "/data", "--console-address", ":9001"},
		},
		Started: true,
	})
	if err != nil {
		return nil, err
	}
	host, err := container.Host(ctx)
	if err != nil {
		return nil, err
	}
	port, err := container.MappedPort(ctx, "9000/tcp")
	if err != nil {
		return nil, err
	}
	endpoint := net.JoinHostPort(host, port.Port())
	admin, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(accessKey, secretKey, ""), Secure: false})
	if err != nil {
		return nil, err
	}
	return &server{container: container, endpoint: endpoint, admin: admin}, nil
}
