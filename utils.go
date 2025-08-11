package auditer

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Log(s string) {
	log.Println("[AUDITER] => ", s)
}

func NewGormDB(db *gorm.DB) (*gorm.DB, error) {
	newDB, err := gorm.Open(mysql.New(mysql.Config{Conn: db.ConnPool}), db.Config)
	if err != nil {
		return nil, err
	}

	return newDB, nil
}
