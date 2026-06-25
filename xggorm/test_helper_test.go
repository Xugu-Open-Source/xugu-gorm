package xggorm

import (
	"reflect"

	"github.com/jinzhu/gorm"
)

func newTestDialect() *xugu {
	return &xugu{config: defaultConfig()}
}

func testStructField(t reflect.Type, settings map[string]string, opts ...func(*gorm.StructField)) *gorm.StructField {
	sf := &gorm.StructField{
		Struct:      reflect.StructField{Type: t, Tag: `gorm:""`},
		TagSettings: settings,
	}
	for _, opt := range opts {
		opt(sf)
	}
	return sf
}
