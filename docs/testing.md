# testing

Testing utilities including tag-based test filtering, network helpers, and cryptographic key generation.

## Import

```go
import gotesting "github.com/foomo/go/testing"
import tagx "github.com/foomo/go/testing/tag"
```

## Tag-Based Test Filtering

### Why not build tags?

Go's only built-in mechanism for selectively running tests is [build tags](https://pkg.go.dev/cmd/go#hdr-Build_constraints) (`//go:build integration`). Build tags work at the **file level** — an entire file is either compiled or excluded. This has several drawbacks:

- You must split tests across separate files just to control which ones run.
- You can only **include** files that match; there is no way to **exclude** a specific tag while running everything else.
- Tags are resolved at compile time, so switching between tag sets requires a full rebuild.

This package takes a different approach: tag filtering happens at **runtime** via the `GO_TEST_TAGS` environment variable. Tests declare their tags with a single function call and the filter supports both **includes** and **excludes**, giving you fine-grained control without restructuring your test files.

### How it works

Set the `GO_TEST_TAGS` environment variable to a comma-separated list of tags. Prefix a tag with `-` to exclude it.

| `GO_TEST_TAGS` | Test tagged `integration` | Test tagged `short` |
|---|---|---|
| *(unset)* | runs | runs |
| `integration` | runs | skipped |
| `short` | skipped | runs |
| `integration,short` | runs | runs |
| `-integration` | skipped | runs |
| `short,-integration` | skipped | runs |

**Rules:**

- When `GO_TEST_TAGS` is **unset**, all tagged tests run (no filtering).
- When only **include** tags are listed, a test must match at least one to run.
- When only **exclude** tags are listed (all prefixed with `-`), any matching test is skipped; non-matching tests still run.
- **Excludes always win** — if a test matches both an include and an exclude, it is skipped.

### Tags

```go
func Tags(tb testing.TB, tags ...tagx.Tag)
```

Marks a test with the given tags and skips it if the current `GO_TEST_TAGS` rules say so. Call it as the first line in your test function.

### SkipTags

```go
func SkipTags(tags ...tagx.Tag) bool
```

Returns `true` if the given tags should be skipped under the current `GO_TEST_TAGS` value. Useful when you need the boolean result without calling `t.Skip` yourself.

### Tag Constants

```go
const (
	Always      Tag = "always"
	Benchmark   Tag = "benchmark"
	Blocking    Tag = "blocking"
	CI          Tag = "ci"
	CPU         Tag = "cpu"
	Docker      Tag = "docker"
	E2          Tag = "e2e"
	Generate    Tag = "generate"
	Integration Tag = "integration"
	Load        Tag = "load"
	Memory      Tag = "memory"
	MemoryLeak  Tag = "memoryleak"
	Mutex       Tag = "mutex"
	MutexLeak   Tag = "mutexleak"
	Parallel    Tag = "parallel"
	Performance Tag = "performance"
	Profile     Tag = "profile"
	Race        Tag = "race"
	Regression  Tag = "regression"
	Safe        Tag = "safe"
	Security    Tag = "security"
	Sequence    Tag = "sequence"
	Short       Tag = "short"
	Skip        Tag = "skip"
	Suite       Tag = "suite"
	Table       Tag = "table"
	Unsafe      Tag = "unsafe"
	Update      Tag = "update"
)
```

### Examples

```go
func TestDatabaseIntegration(t *testing.T) {
	gotesting.Tags(t, tagx.Integration)
	// test body ...
}

func TestQuickCheck(t *testing.T) {
	gotesting.Tags(t, tagx.Short)
	// test body ...
}
```

```bash
# No filter — all tagged tests run
go test ./...

# Run only integration tests
GO_TEST_TAGS=integration go test ./...

# Run everything except integration tests
GO_TEST_TAGS=-integration go test ./...

# Run short and integration, but not performance
GO_TEST_TAGS=short,integration,-performance go test ./...
```

## TestMain Helpers

### M

```go
type M interface {
	Run() int
}
```

Interface representing `testing.M`, useful for abstracting `TestMain` behavior.

### MFunc

```go
type MFunc func() int
```

A wrapper type that implements the `M` interface. Useful for adapting `testing.M` to libraries like `goleak` that accept an `M`-like interface.

```go
func TestMain(m *testing.M) {
	goleak.VerifyTestMain(gotesting.MFunc(func() int {
		return m.Run()
	}))
}
```

## Network Helpers

### FreePort

```go
func FreePort(tb testing.TB) int
```

Returns a free port on localhost. Calls `tb.Fatal` on error.

```go
func TestServer(t *testing.T) {
	port := gotesting.FreePort(t)
	// port = 54321
}
```

### FreePorts

```go
func FreePorts(tb testing.TB, n int) []int
```

Returns `n` free ports on localhost. Calls `tb.Fatal` on error. All listeners are held open until the call returns, so the returned ports are guaranteed not to collide with each other.

```go
func TestCluster(t *testing.T) {
	ports := gotesting.FreePorts(t, 3)
	// ports = [54321, 54322, 54323]
}
```

### WaitForFreePorts

```go
func WaitForFreePorts(tb testing.TB, ports ...int)
```

Waits in parallel for TCP connections to succeed on each of the given localhost ports. Each wait has a 10s timeout; `tb.Fatal` is called once with all failures after every wait has ended. Useful for blocking until services started by the test have come up.

```go
func TestServerStarts(t *testing.T) {
	port := gotesting.FreePort(t)
	go startServer(t, port)
	gotesting.WaitForFreePorts(t, port)
	// server is now reachable
}
```

## Cryptographic Key Generation

Helpers for generating key pairs in tests. Keys are written to temporary files and cleaned up automatically.

### RSA

```go
func GenerateRSAPrivateKey(t *testing.T) *rsa.PrivateKey
func EncodeRSAPrivateKey(t *testing.T, privateKey *rsa.PrivateKey) string
func EncodeRSAPublicKey(t *testing.T, publicKey *rsa.PublicKey) string
func GenerateRSAKeyPair(t *testing.T) (public, private string)
func GenerateRSAPublicKey(t *testing.T, privateKey *rsa.PrivateKey, filePath string)
```

### ED25519

```go
func GenerateED25519PrivateKey(tb testing.TB) ed25519.PrivateKey
func EncodeED25519PrivateKey(tb testing.TB, privateKey ed25519.PrivateKey) string
func EncodeED25519PublicKey(tb testing.TB, publicKey ed25519.PublicKey) string
func GenerateED25519KeyPair(tb testing.TB) (public, private string)
func GenerateED25519PublicKey(tb testing.TB, privateKey ed25519.PrivateKey, filePath string)
```

### Example

```go
func TestJWT(t *testing.T) {
	// Generate RSA key pair (files cleaned up after test)
	publicKeyPath, privateKeyPath := gotesting.GenerateRSAKeyPair(t)

	// Or generate ED25519 keys
	edPub, edPriv := gotesting.GenerateED25519KeyPair(t)
}
```

## ExampleTB

### ExampleTB

```go
type ExampleTB struct {
	testing.TB
	// unexported fields
}

func NewExampleTB() *ExampleTB
```

A lightweight `testing.TB` implementation for use in `Example*` test functions. Since `Example` functions cannot receive a `*testing.T`, `ExampleTB` provides a minimal substitute that writes output to `os.Stdout` and derives its name from the calling function via `runtime.CallerFunc`.

Implements: `Name`, `Helper`, `Cleanup`, `Fail`, `FailNow`, `Failed`, `Error`, `Errorf`, `Fatal`, `Fatalf`, `Log`, `Logf`, `Skip`, `SkipNow`, `Skipf`, `Skipped`, `Setenv`, `Chdir`, `TempDir`, `Context`, `Output`, `Run`.

### Example

```go
func ExampleFreePort() {
	tb := gotesting.NewExampleTB()
	addr := gotesting.FreePort(tb)
	fmt.Println(addr)
}
```
