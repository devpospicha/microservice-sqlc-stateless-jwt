package models

import (
	"time"

	"gorm.io/gorm"
)

type RoomType struct {
	ID        uint    `gorm:"primaryKey"`
	TypeName  string  `gorm:"size:50;not null;unique"`
	BasePrice float64 `gorm:"type:decimal(10,2);not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Rooms     []Room         `gorm:"foreignKey:RoomTypeID"`
}

type Room struct {
	ID         uint   `gorm:"primaryKey"`
	Name       string `gorm:"size:10;not null;uniqueIndex"`
	RoomTypeID uint   `gorm:"not null"` // Foreign Key
	Status     string `gorm:"size:20;default:'Available'"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}
