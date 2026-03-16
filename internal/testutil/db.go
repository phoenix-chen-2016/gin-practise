package testutil

import (
	"gin-practise/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func NewInMemoryDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("failed to open in-memory database: " + err.Error())
	}
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		panic("failed to migrate in-memory database: " + err.Error())
	}
	return db
}
