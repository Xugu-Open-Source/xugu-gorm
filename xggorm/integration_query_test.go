//go:build integration

package xggorm

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIntegration_Pluck(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	require.NoError(t, db.Create(&integrationUser{
		Name: "pluck-a", Email: "pa-" + uniqueSuffix() + "@example.com", Age: 1, Active: true, Score: 1,
	}).Error)
	require.NoError(t, db.Create(&integrationUser{
		Name: "pluck-b", Email: "pb-" + uniqueSuffix() + "@example.com", Age: 2, Active: true, Score: 2,
	}).Error)

	var names []string
	require.NoError(t, db.Model(&integrationUser{}).Order("name").Pluck("name", &names).Error)
	assert.Contains(t, names, "pluck-a")
	assert.Contains(t, names, "pluck-b")
}

func TestIntegration_RawScan(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "raw", Email: "raw-" + uniqueSuffix() + "@example.com", Age: 3, Active: true, Score: 3}
	require.NoError(t, db.Create(&user).Error)

	var name string
	require.NoError(t, db.Raw("SELECT name FROM xggorm_it_users WHERE id = ?", user.ID).Scan(&name).Error)
	assert.Equal(t, "raw", name)
}

func TestIntegration_LimitOffsetOrder(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	for i := 1; i <= 5; i++ {
		require.NoError(t, db.Create(&integrationArticle{
			Title: fmt.Sprintf("title-%d", i), Content: "c", Views: i, Amount: float64(i),
		}).Error)
	}

	var rows []integrationArticle
	require.NoError(t, db.Order("views desc").Limit(2).Offset(1).Find(&rows).Error)
	require.Len(t, rows, 2)
	assert.Equal(t, 4, rows[0].Views)
	assert.Equal(t, 3, rows[1].Views)
}

func TestIntegration_OmitSelect(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "omit", Email: "omit-" + uniqueSuffix() + "@example.com", Age: 5, Active: true, Score: 5, Remark: "secret"}
	require.NoError(t, db.Create(&user).Error)

	var found integrationUser
	require.NoError(t, db.Select("name", "email").Omit("remark").First(&found, user.ID).Error)
	assert.Equal(t, "omit", found.Name)
	assert.Empty(t, found.Remark)
}

func TestIntegration_FirstOrCreate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationOrder{})

	code := "ord-" + uniqueSuffix()
	var order integrationOrder
	result := db.Where(integrationOrder{Code: code}).Attrs(integrationOrder{Status: "new"}).FirstOrCreate(&order)
	require.NoError(t, result.Error)
	assert.NotZero(t, order.ID)
	assert.Equal(t, "new", order.Status)

	var count int64
	require.NoError(t, db.Model(&integrationOrder{}).Where("code = ?", code).Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func TestIntegration_SaveInsertAndUpdate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationOrder{})

	order := integrationOrder{Code: "save-" + uniqueSuffix(), Status: "created"}
	require.NoError(t, db.Save(&order).Error)
	require.NotZero(t, order.ID)

	order.Status = "paid"
	require.NoError(t, db.Save(&order).Error)

	var found integrationOrder
	require.NoError(t, db.First(&found, order.ID).Error)
	assert.Equal(t, "paid", found.Status)
}

func TestIntegration_TakeAndLast(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	require.NoError(t, db.Create(&integrationArticle{Title: "a", Content: "c", Views: 1, Amount: 1}).Error)
	require.NoError(t, db.Create(&integrationArticle{Title: "z", Content: "c", Views: 9, Amount: 9}).Error)

	var one integrationArticle
	require.NoError(t, db.Where("views = ?", 1).Take(&one).Error)
	assert.Equal(t, 1, one.Views)

	var last integrationArticle
	require.NoError(t, db.Order("views desc").Limit(1).Take(&last).Error)
	assert.Equal(t, 9, last.Views)
}

func TestIntegration_DeleteWithWhere(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	require.NoError(t, db.Create(&integrationUser{
		Name: "del", Email: "del-" + uniqueSuffix() + "@example.com", Age: 1, Active: true, Score: 1,
	}).Error)

	require.NoError(t, db.Where("name = ?", "del").Delete(&integrationUser{}).Error)
	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Where("name = ?", "del").Count(&count).Error)
	assert.Equal(t, int64(0), count)
}

func TestIntegration_UpdateWithClauseExpr(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	article := integrationArticle{Title: "expr", Content: "c", Views: 1, Amount: 10}
	require.NoError(t, db.Create(&article).Error)

	require.NoError(t, db.Model(&article).Where("id = ?", article.ID).Updates(map[string]interface{}{
		"views":  gorm.Expr("views + ?", 5),
		"amount": 20,
	}).Error)

	var found integrationArticle
	require.NoError(t, db.First(&found, article.ID).Error)
	assert.Equal(t, 6, found.Views)
	assert.Equal(t, float64(20), found.Amount)
}

func TestIntegration_UpdateColumn(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	article := integrationArticle{Title: "uc", Content: "c", Views: 2, Amount: 2}
	require.NoError(t, db.Create(&article).Error)

	require.NoError(t, db.Model(&article).UpdateColumn("views", 99).Error)

	var found integrationArticle
	require.NoError(t, db.First(&found, article.ID).Error)
	assert.Equal(t, 99, found.Views)
}

func TestIntegration_ScanStruct(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{
		Name: "scan", Email: "scan-" + uniqueSuffix() + "@example.com", Age: 7, Active: true, Score: 7,
	}
	require.NoError(t, db.Create(&user).Error)

	var row struct {
		ID   int64
		Name string
	}
	require.NoError(t, db.Raw("SELECT id, name FROM xggorm_it_users WHERE id = ?", user.ID).Scan(&row).Error)
	assert.Equal(t, user.ID, row.ID)
	assert.Equal(t, "scan", row.Name)
}

func TestIntegration_CountDistinct(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	require.NoError(t, db.Create(&integrationUser{
		Name: "d1", Email: "d1-" + uniqueSuffix() + "@example.com", Age: 1, Active: true, Score: 1,
	}).Error)
	require.NoError(t, db.Create(&integrationUser{
		Name: "d2", Email: "d2-" + uniqueSuffix() + "@example.com", Age: 1, Active: true, Score: 1,
	}).Error)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Distinct("age").Count(&count).Error)
	assert.GreaterOrEqual(t, count, int64(1))
}

func TestIntegration_UpdateColumns(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	article := integrationArticle{Title: "ucol", Content: "c", Views: 1, Amount: 1}
	require.NoError(t, db.Create(&article).Error)

	require.NoError(t, db.Model(&article).UpdateColumns(map[string]interface{}{
		"views":  50,
		"amount": 9.9,
	}).Error)

	var found integrationArticle
	require.NoError(t, db.First(&found, article.ID).Error)
	assert.Equal(t, 50, found.Views)
	assert.InDelta(t, 9.9, found.Amount, 0.01)
}
