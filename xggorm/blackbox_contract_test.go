package xggorm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExactCandidateBlackBoxScriptContract(t *testing.T) {
	script := readRepositoryFile(t, "scripts", "test-blackbox.sh")
	workflow := readRepositoryFile(t, ".github", "workflows", "test.yml")

	assert.Contains(t, script, `XUGU_GORM_CANDIDATE_SHA`)
	assert.Contains(t, script, `GOWORK=off GONOSUMDB="$module"`)
	assert.Contains(t, script, `artifact_sha256="$(sha256sum`)
	assert.Contains(t, script, `candidate_artifact_sha256=%s`)
	assert.NotContains(t, script, `resolved_sum`)
	assert.Contains(t, script, `go mod download "$module@$version"`)
	assert.Contains(t, script, `go list -m -json "$module@$version"`)
	assert.Contains(t, script, `':(exclude)tests/blackbox'`)
	assert.NotContains(t, script, "GOSUMDB=off")
	assert.NotContains(t, script, "XUGU_GORM_VERSION")
	assert.NotContains(t, workflow, "default: v1.9.10-xugu")
	assert.Contains(t, workflow, "xugu_gorm_candidate_sha")
}

func readRepositoryFile(t *testing.T, parts ...string) string {
	t.Helper()
	pathParts := append([]string{".."}, parts...)
	content, err := os.ReadFile(filepath.Join(pathParts...))
	require.NoError(t, err)
	return strings.ReplaceAll(string(content), "\r\n", "\n")
}
