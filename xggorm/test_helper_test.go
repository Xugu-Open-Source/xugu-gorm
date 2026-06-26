package xggorm

// 单元测试无 build tag。集成测试见仓库根目录 TESTING.md。

import (
	"bytes"
	"context"
	"testing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func newTestDialector() Dialector {
	precision := defaultDatetimePrecision
	return Dialector{Config: &Config{DefaultDatetimePrecision: &precision}}
}

type testClauseBuilder struct {
	bytes.Buffer
}

func (b *testClauseBuilder) WriteQuoted(field interface{}) {}

func (b *testClauseBuilder) AddVar(writer clause.Writer, vars ...interface{}) {}

func (b *testClauseBuilder) AddError(err error) error { return err }

func newTestStatement(t *testing.T, table string) *gorm.Statement {
	t.Helper()
	d := newTestDialector()
	db := &gorm.DB{Config: &gorm.Config{Dialector: d}}
	return &gorm.Statement{
		DB:      db,
		Table:   table,
		Context: context.Background(),
	}
}
