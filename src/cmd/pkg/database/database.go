package database

import (
	"fmt"
	"log"
	"os"

	"github.com/zaheershaikh936/go-url-shortener.git/src/cmd/features/schema"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() (*gorm.DB, error) {
	url := os.Getenv("DB")
	var err error
	DB, err = gorm.Open(postgres.Open(url), &gorm.Config{ Logger: logger.Default.LogMode(logger.Info) })
	if err != nil {log.Fatal("failed to connect database")}
	db_sql, err := DB.DB()
	if err != nil {log.Fatal("failed to connect database")}
	db_sql.SetMaxIdleConns(10)
	db_sql.SetMaxOpenConns(100)
	fmt.Println("database init is all good ready to connect")
	DB.AutoMigrate(&schema.Url{})
	return DB, err
}