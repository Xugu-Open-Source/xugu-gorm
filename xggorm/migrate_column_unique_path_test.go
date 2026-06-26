package xggorm

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

// 验证 go.mod 所钉 GORM 版本的 Migrator 接口是否声明 MigrateColumnUnique。
// v1.25.0-xugu 分支应钉 v1.25.0，本测试预期为 false。
// v1.25.6+ 才有接口方法；v1.25.7+ 父类 MigrateColumn 末尾才会调用它（xugu 方言重写 MigrateColumn，仍走内联 unique）。
func TestGORM_MigratorInterface_MigrateColumnUnique(t *testing.T) {
	_, ok := reflect.TypeOf((*gorm.Migrator)(nil)).Elem().MethodByName("MigrateColumnUnique")
	t.Logf("gorm.Migrator.MigrateColumnUnique present: %v", ok)
	assert.False(t, ok)
}
