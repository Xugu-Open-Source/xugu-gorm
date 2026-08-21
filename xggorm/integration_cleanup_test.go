//go:build integration

package xggorm

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntegration_CleanupAfterChildFailure(t *testing.T) {
	if os.Getenv("XUGU_TEST_FORCE_CLEANUP_FAILURE") == "1" {
		db := openTestDB(t)
		setupTable(t, db, &schemaProbeModel{})
		t.Fatal("intentional child failure to verify cleanup")
	}

	prefix := fmt.Sprintf("xggorm_fail_%d", os.Getpid())
	cmd := exec.Command(os.Args[0], "-test.run=^TestIntegration_CleanupAfterChildFailure$")
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "XUGU_TEST_FORCE_CLEANUP_FAILURE=") && !strings.HasPrefix(entry, "XUGU_TEST_PREFIX=") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	cmd.Env = append(cmd.Env, "XUGU_TEST_FORCE_CLEANUP_FAILURE=1", "XUGU_TEST_PREFIX="+prefix)
	output, err := cmd.CombinedOutput()
	require.Error(t, err, "child test must fail after creating a table")
	require.NotContains(t, string(output), "integration cleanup left")
	require.NoError(t, assertIntegrationCleanupForPrefix(os.Getenv("XUGU_TEST_DSN"), prefix))
}
