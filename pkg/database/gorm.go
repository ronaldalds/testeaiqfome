package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"
)

type DB struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	TimeZone string
	Schema   string
}

func (d *DB) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=%s search_path=%s client_encoding=UTF8",
		d.Host, d.Port, d.User, d.Password, d.Database, d.TimeZone, d.Schema,
	)
}

func NewGorm(dialector gorm.Dialector, opt ...gorm.Option) (*gorm.DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := gorm.Open(dialector, opt...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to the database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get *sql.DB from GORM: %v", err)
	}

	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(time.Minute * 10)

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %v", err)
	}

	log.Println("Connected to Gorm and schema is set up.")
	return db, nil
}
