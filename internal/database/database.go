package database

import (
	"gin-practise/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func New(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&model.Task{}); err != nil {
		return nil, err
	}

	return db, nil
}
