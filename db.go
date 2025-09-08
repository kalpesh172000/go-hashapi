package main

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

type Users struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"type:text;not null" json:"name" binding:"required"`
	Email        string    `gorm:"type:text;uniqueIndex;not null" json:"email" binding:"required,email"`
	PasswordHash string    `gorm:"type:text;not null" json:"-"` // omit from JSON response
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func GetConnection() *gorm.DB {
	dsn := "host=localhost user=kalpesh password=1100 dbname=testdb port=5432 sslmode=disable TimeZone=Asia/Kolkata"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("failed to connect to database: %v", err))
	}

	err = db.AutoMigrate(&Users{})
	if err != nil {
		panic(fmt.Sprintf("migration failed: %v", err))
	}

	return db
}
