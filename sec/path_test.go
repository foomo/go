package sec_test

import (
	"fmt"
	"testing"

	"github.com/foomo/go/sec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ExampleFilename() {
	path, err := sec.Filename("/tmp", "a", "b", "file.txt")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(path)

	// Output: /tmp/a/b/file.txt
}

func ExampleFilename_traversal() {
	_, err := sec.Filename("/tmp", "../etc/passwd")
	fmt.Println(err)

	// Output: path traversal attempt
}

// TestFilename verifies that Filename safely joins paths within a root directory,
// preventing path traversal attacks (gosec G304 / CWE-22).
func TestFilename(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		root    string
		elem    []string
		want    string
		wantErr string
	}{
		{
			name: "valid simple path",
			root: "/tmp",
			elem: []string{"file.txt"},
			want: "/tmp/file.txt",
		},
		{
			name: "valid nested path",
			root: "/tmp",
			elem: []string{"a", "b", "file.txt"},
			want: "/tmp/a/b/file.txt",
		},
		{
			name:    "traversal blocked",
			root:    "/tmp",
			elem:    []string{"../etc/passwd"},
			wantErr: "path traversal attempt",
		},
		{
			name:    "traversal via nested elements",
			root:    "/tmp",
			elem:    []string{"a", "../../etc/passwd"},
			wantErr: "path traversal attempt",
		},
		{
			name:    "empty root",
			root:    "",
			elem:    []string{"file.txt"},
			wantErr: "root required",
		},
		{
			name: "empty elem",
			root: "/tmp",
			want: "/tmp",
		},
		{
			name:    "null byte in element",
			root:    "/tmp",
			elem:    []string{"file\x00.txt"},
			wantErr: "null byte in path element",
		},
		{
			name:    "null byte in root",
			root:    "/tmp\x00evil",
			elem:    []string{"file.txt"},
			wantErr: "null byte in root path",
		},
		{
			name:    "sibling prefix blocked",
			root:    "/srv/data",
			elem:    []string{"../data-secret/x"},
			wantErr: "path traversal attempt",
		},
		{
			name:    "traversal from dot root blocked",
			root:    ".",
			elem:    []string{"../x"},
			wantErr: "path traversal attempt",
		},
		{
			name:    "traversal from parent root blocked",
			root:    "..",
			elem:    []string{"../x"},
			wantErr: "path traversal attempt",
		},
		{
			name: "dot root",
			root: ".",
			elem: []string{"x"},
			want: "x",
		},
		{
			name: "slash root",
			root: "/",
			elem: []string{"x"},
			want: "/x",
		},
		{
			name: "parent root",
			root: "..",
			elem: []string{"x"},
			want: "../x",
		},
		{
			name: "dot slash root",
			root: "./x",
			elem: []string{"file.txt"},
			want: "x/file.txt",
		},
		{
			name: "trailing slash root",
			root: "/tmp/",
			elem: []string{"file.txt"},
			want: "/tmp/file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := sec.Filename(tt.root, tt.elem...)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
