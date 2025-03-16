package database

import "time"

type Article struct {
	ID        uint      `gorm:"primaryKey"` // 主键
	UserID    uint64    `gorm:"type:int"`
	Title     string    `gorm:"size:255;not null"` // 文章标题
	Subtitle  string    `gorm:"size:255"`          // 副标题
	Body      string    `gorm:"type:text"`         // 正文
	Summary   string    `gorm:"type:text"`         // 简介
	CreatedAt time.Time // 创建时间（GORM会自动赋值）
	UpdatedAt time.Time // 修改时间（GORM会自动赋值）
}
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"size:255;not null"`
	Password string `gorm:"size:255;not null"`
}
