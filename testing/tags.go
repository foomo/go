package testing

import (
	"os"
	"strings"
	"testing"

	tagx "github.com/foomo/go/testing/tag"
)

// EnvTestTags is the environment variable Tags and SkipTags read for the
// comma-separated list of tags to include or, prefixed with "-", exclude.
const EnvTestTags = "GO_TEST_TAGS"

// Tags defines the tags that the test should run under.
//
// For example:
//
//	func TestDemo(t *testing.T) {
//	  testing.Tags(t, tagx.Integration, tagx.Short)
//	}
//
// Results being run with:
//
//   - no tags
//   - `GO_TEST_TAGS=fast`
//   - `GO_TEST_TAGS=integration`
//   - `GO_TEST_TAGS=fast,integration`
//
// But would be skipped with:
//
//   - `GO_TEST_TAGS=-fast`
//   - `GO_TEST_TAGS=-integration`
//   - `GO_TEST_TAGS=fast,-integration`
func Tags(tb testing.TB, tags ...tagx.Tag) {
	tb.Helper()

	// always skip if no tags are provided so it can be used as block tests
	if len(tags) == 0 {
		tb.Skip("skipping untagged test")
		return
	}

	if SkipTags(tags...) {
		tb.Skipf("skipping test with tag: %s", tags)
	}
}

// SkipTags returns true if the tag rules apply
func SkipTags(tags ...tagx.Tag) bool {
	// always skip if no tags are provided so it can be used as block tests
	if len(tags) == 0 {
		return true
	}

	envTags := os.Getenv(EnvTestTags)
	// always return false if there are non tags defined
	if envTags == "" {
		return false
	}

	// translate tags
	allExclude := true
	envTagsMap := make(map[tagx.Tag]bool, len(tags))

	for s := range strings.SplitSeq(envTags, ",") {
		s = strings.TrimSpace(s)
		include := !strings.HasPrefix(s, "-")

		envTagsMap[tagx.Tag(strings.TrimPrefix(s, "-"))] = include
		if include {
			allExclude = false
		}
	}

	var (
		anyFound   bool
		anyInclude bool
		anyExclude bool
	)

	for _, v := range tags {
		include, ok := envTagsMap[v]
		if ok {
			anyFound = true

			if include {
				anyInclude = true
			} else {
				anyExclude = true
			}
		}
	}

	if allExclude && !anyFound {
		return false
	}

	return !anyInclude || anyExclude
}
