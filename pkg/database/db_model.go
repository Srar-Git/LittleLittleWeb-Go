package database

import "time"

const (
	ARTICLE_TYPE_PUBLIC  = "public"
	ARTICLE_TYPE_PRIVATE = "private"
)

type Article struct {
	ID         uint       `gorm:"primaryKey"` // 主键
	AuthorID   uint64     `gorm:"type:uint"`
	Title      string     `gorm:"size:255;not null"` // 文章标题
	Subtitle   string     `gorm:"size:255"`          // 副标题
	Body       string     `gorm:"type:text"`         // 正文
	Summary    string     `gorm:"type:text"`         // 简介
	Type       string     `gorm:"type:text"`
	CreatedAt  time.Time  // 创建时间（GORM会自动赋值）
	UpdatedAt  time.Time  // 修改时间（GORM会自动赋值）
	Categories []Category `gorm:"many2many:article_categories;"`
}

// 分类模型
type Category struct {
	ID       uint      `gorm:"primaryKey"`
	Name     string    `gorm:"size:255;not null"`
	Articles []Article `gorm:"many2many:article_categories;"`
}

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"size:255;not null"`
	Password string `gorm:"size:255;not null"`
}
