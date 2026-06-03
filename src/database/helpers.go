package database

import (
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"os"
	"time"
)

type DBConfig struct {
	DB *gorm.DB
}

func GetDBConfig() *DBConfig {
	db, err := GetDB().DB()
	if err != nil {
		panic(err)
	}
	
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	
	return &DBConfig{
		DB: GetDB(),
	}
}

func GetDB() *gorm.DB {
	return DB
}

func BeginTransaction() *gorm.DB {
	return DB.Begin()
}

func (c *DBConfig) Transaction(fn func(*gorm.DB) error) error {
	return c.DB.Transaction(fn)
}

func (c *DBConfig) Raw(sql string, values ...interface{}) *gorm.DB {
	return c.DB.Raw(sql, values...)
}

func (c *DBConfig) Exec(sql string, values ...interface{}) *gorm.DB {
	return c.DB.Exec(sql, values...)
}

func SetLogMode(mode logger.LogLevel) {
	DB.Logger.LogMode(mode)
}

func GetTables() []string {
	var tables []string
	DB.Select(&tables, "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")
	return tables
}

func DropTable(tableName string) error {
	return DB.Migrator().DropTable(tableName)
}

func ClearTable(tableName string) error {
	return DB.Exec("DELETE FROM " + tableName).Error
}

func GetTableCount(tableName string) (int64, error) {
	var count int64
	err := DB.Table(tableName).Count(&count).Error
	return count, err
}

func BackupDatabase(destPath string) error {
	sourcePath := os.Getenv("DB_PATH")
	if sourcePath == "" {
		sourcePath = "./data/shuttle.db"
	}
	
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return err
	}
	
	return os.WriteFile(destPath, source, 0644)
}
