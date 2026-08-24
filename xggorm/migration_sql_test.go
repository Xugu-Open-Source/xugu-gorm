package xggorm

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"log"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func metadataContractCases() []struct {
	name  string
	query string
	args  []driver.Value
	call  func(*xugu) bool
} {
	return []struct {
		name  string
		query string
		args  []driver.Value
		call  func(*xugu) bool
	}{
		{"table", `SELECT count(*) FROM all_tables t JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ?`, []driver.Value{"APP", "users"}, func(d *xugu) bool { return d.HasTable("APP.users") }},
		{"column", `SELECT count(*) FROM all_columns c JOIN all_tables t ON t.db_id = c.db_id AND t.table_id = c.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND c.col_name = ?`, []driver.Value{"APP", "users", "email"}, func(d *xugu) bool { return d.HasColumn("APP.users", "email") }},
		{"index", `SELECT count(*) FROM all_indexes i JOIN all_tables t ON t.db_id = i.db_id AND t.table_id = i.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND UPPER(i.index_name) = UPPER(?)`, []driver.Value{"APP", "users", "idx_users_email"}, func(d *xugu) bool { return d.HasIndex("APP.users", "idx_users_email") }},
		{"foreign key", `SELECT count(*) FROM all_constraints c JOIN all_tables t ON t.db_id = c.db_id AND t.table_id = c.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND UPPER(c.cons_name) = UPPER(?)`, []driver.Value{"APP", "users", "fk_users_role"}, func(d *xugu) bool { return d.HasForeignKey("APP.users", "fk_users_role") }},
	}
}

func TestMetadataChecksSQLContracts(t *testing.T) {
	for _, tc := range metadataContractCases() {
		t.Run(tc.name, func(t *testing.T) {
			dialect, mock := newSQLMockDialect(t)
			mock.ExpectQuery(exactSQL(tc.query)).WithArgs(tc.args...).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			assert.True(t, tc.call(dialect))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

// TestMetadataChecksBindNullSchemaForUnqualifiedTables is a regression test:
// unqualified table names must bind a NULL schema parameter so the metadata
// predicate `sc.schema_name = COALESCE(?, CURRENT_SCHEMA())` falls back to the
// session schema. Binding an empty string instead made COALESCE return an
// empty string (not NULL), so the predicate never matched and every
// unqualified HasTable/HasColumn/HasIndex/HasForeignKey check was permanently
// false (live failure: AutoMigrate E9016 re-creates, DropTableIfExists skips).
func TestMetadataChecksBindNullSchemaForUnqualifiedTables(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  []driver.Value
		call  func(*xugu) bool
		query string
	}{
		{
			name:  "table",
			args:  []driver.Value{nil, "users"},
			call:  func(d *xugu) bool { return d.HasTable("users") },
			query: `SELECT count(*) FROM all_tables t JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ?`,
		},
		{
			name:  "column",
			args:  []driver.Value{nil, "users", "email"},
			call:  func(d *xugu) bool { return d.HasColumn("users", "email") },
			query: `SELECT count(*) FROM all_columns c JOIN all_tables t ON t.db_id = c.db_id AND t.table_id = c.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND c.col_name = ?`,
		},
		{
			name:  "index",
			args:  []driver.Value{nil, "users", "idx_users_email"},
			call:  func(d *xugu) bool { return d.HasIndex("users", "idx_users_email") },
			query: `SELECT count(*) FROM all_indexes i JOIN all_tables t ON t.db_id = i.db_id AND t.table_id = i.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND UPPER(i.index_name) = UPPER(?)`,
		},
		{
			name:  "foreign key",
			args:  []driver.Value{nil, "users", "fk_users_role"},
			call:  func(d *xugu) bool { return d.HasForeignKey("users", "fk_users_role") },
			query: `SELECT count(*) FROM all_constraints c JOIN all_tables t ON t.db_id = c.db_id AND t.table_id = c.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND UPPER(c.cons_name) = UPPER(?)`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dialect, mock := newSQLMockDialect(t)
			mock.ExpectQuery(exactSQL(tc.query)).WithArgs(tc.args...).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			assert.True(t, tc.call(dialect))
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestMetadataChecksDistinguishMissingObjectsFromDiagnosticErrors(t *testing.T) {
	for _, tc := range metadataContractCases() {
		t.Run(tc.name+" missing", func(t *testing.T) {
			dialect, mock := newSQLMockDialect(t)
			mock.ExpectQuery(exactSQL(tc.query)).WithArgs(tc.args...).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
			assert.False(t, tc.call(dialect))
			require.NoError(t, mock.ExpectationsWereMet())
		})
		t.Run(tc.name+" query error", func(t *testing.T) {
			dialect, mock := newSQLMockDialect(t)
			mock.ExpectQuery(exactSQL(tc.query)).WithArgs(tc.args...).WillReturnError(errors.New("metadata unavailable"))
			var diagnostics strings.Builder
			previous := log.Writer()
			log.SetOutput(&diagnostics)
			t.Cleanup(func() { log.SetOutput(previous) })
			assert.False(t, tc.call(dialect))
			assert.Contains(t, diagnostics.String(), "metadata unavailable")
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCurrentDatabaseSQLContract(t *testing.T) {
	dialect, mock := newSQLMockDialect(t)
	mock.ExpectQuery(exactSQL("select current_database")).
		WillReturnRows(sqlmock.NewRows([]string{"current_database"}).AddRow("SYSTEM"))

	assert.Equal(t, "SYSTEM", dialect.CurrentDatabase())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestCurrentDatabaseReturnsEmptyNameOnQueryError(t *testing.T) {
	dialect, mock := newSQLMockDialect(t)
	mock.ExpectQuery(exactSQL("select current_database")).
		WillReturnError(errors.New("current database unavailable"))

	assert.Empty(t, dialect.CurrentDatabase())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSavepointHelpersSQLContracts(t *testing.T) {
	db, mock := newSQLMockGORM(t)
	mock.ExpectExec(exactSQL("SAVEPOINT before_update")).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(exactSQL("ROLLBACK TO SAVEPOINT before_update")).WillReturnResult(sqlmock.NewResult(0, 0))

	require.NoError(t, SavePoint(db, "before_update"))
	require.NoError(t, RollbackTo(db, "before_update"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestSavepointHelpersReturnExecutionErrors(t *testing.T) {
	cases := []struct {
		name  string
		query string
		call  func(*gorm.DB) error
	}{
		{
			name:  "savepoint",
			query: "SAVEPOINT before_update",
			call: func(db *gorm.DB) error {
				return SavePoint(db, "before_update")
			},
		},
		{
			name:  "rollback to savepoint",
			query: "ROLLBACK TO SAVEPOINT before_update",
			call: func(db *gorm.DB) error {
				return RollbackTo(db, "before_update")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newSQLMockGORM(t)
			wantErr := errors.New("savepoint execution rejected")
			mock.ExpectExec(exactSQL(tc.query)).WillReturnError(wantErr)

			assert.ErrorIs(t, tc.call(db), wantErr)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestSavepointHelpersRejectInvalidNamesBeforeSQLExecution(t *testing.T) {
	for _, tc := range []struct {
		name string
		call func(*gorm.DB, string) error
	}{
		{name: "savepoint", call: SavePoint},
		{name: "rollback to savepoint", call: RollbackTo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newSQLMockGORM(t)

			assert.EqualError(t, tc.call(db, "before-update"), `xugu savepoint name "before-update" is invalid`)
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestModifyColumnSQLContract(t *testing.T) {
	dialect, mock := newSQLMockDialect(t)
	query := "ALTER TABLE `SYSTEM`.`users` ALTER COLUMN `email` varchar(320)"
	mock.ExpectExec(exactSQL(query)).WillReturnResult(sqlmock.NewResult(0, 1))

	require.NoError(t, dialect.ModifyColumn("SYSTEM.users", "email", "varchar(320)"))
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestModifyColumnReturnsExecutionError(t *testing.T) {
	dialect, mock := newSQLMockDialect(t)
	wantErr := errors.New("column change rejected")
	query := "ALTER TABLE `users` ALTER COLUMN `email` varchar(320)"
	mock.ExpectExec(exactSQL(query)).WillReturnError(wantErr)

	assert.ErrorIs(t, dialect.ModifyColumn("users", "email", "varchar(320)"), wantErr)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestRemoveIndexFallbackSequence(t *testing.T) {
	first := "DROP INDEX `users`.`idx_users_email`"
	second := "ALTER TABLE `users` DROP INDEX `idx_users_email`"
	third := "DROP INDEX `idx_users_email`"

	cases := []struct {
		name    string
		setup   func(sqlmock.Sqlmock)
		wantErr error
	}{
		{
			name: "first form succeeds",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(exactSQL(first)).WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name: "falls back to alter table",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(exactSQL(first)).WillReturnError(errors.New("drop index syntax unsupported"))
				mock.ExpectExec(exactSQL(second)).WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name: "falls back to unqualified drop index",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(exactSQL(first)).WillReturnError(errors.New("drop index syntax unsupported"))
				mock.ExpectExec(exactSQL(second)).WillReturnError(errors.New("alter table syntax unsupported"))
				mock.ExpectExec(exactSQL(third)).WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
		{
			name:    "returns final fallback error",
			wantErr: errors.New("index missing"),
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec(exactSQL(first)).WillReturnError(errors.New("drop index syntax unsupported"))
				mock.ExpectExec(exactSQL(second)).WillReturnError(errors.New("alter table syntax unsupported"))
				mock.ExpectExec(exactSQL(third)).WillReturnError(errors.New("index missing"))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dialect, mock := newSQLMockDialect(t)
			tc.setup(mock)

			err := dialect.RemoveIndex("users", "idx_users_email")
			if tc.wantErr != nil {
				assert.EqualError(t, err, tc.wantErr.Error())
			} else {
				assert.NoError(t, err)
			}
			require.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func newSQLMockDialect(t *testing.T) (*xugu, sqlmock.Sqlmock) {
	t.Helper()

	db, mock := newSQLMockDatabase(t)
	return &xugu{db: db, config: defaultConfig()}, mock
}

func newSQLMockGORM(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	sqlDB, mock := newSQLMockDatabase(t)
	db, err := gorm.Open("xugu", sqlDB)
	require.NoError(t, err)
	db.LogMode(false)
	return db, mock
}

func newSQLMockDatabase(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db, mock
}

func exactSQL(query string) string {
	return "^" + regexp.QuoteMeta(query) + "$"
}
