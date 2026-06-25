//go:build integration && gorm1911

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestIntegration_HasColumn_StructVsDatabase verifies GORM v1 semantics:
// scope.HasColumn only checks struct fields; Dialect().HasColumn queries the database.
func TestIntegration_HasColumn_StructVsDatabase(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &schemaProbeModel{})

	scope := db.NewScope(&schemaProbeModel{})
	table := scope.TableName()

	// Struct field check (case-insensitive field name)
	assert.True(t, scope.HasColumn("Name"))
	assert.True(t, scope.HasColumn("code"))
	// scope.HasColumn does NOT query DB for non-struct columns
	assert.False(t, scope.HasColumn("missing_col"))

	// Database column check via dialect
	assert.True(t, scope.Dialect().HasColumn(table, "name"))
	assert.True(t, scope.Dialect().HasColumn(table, "code"))
	assert.False(t, scope.Dialect().HasColumn(table, "missing_col"))
}
