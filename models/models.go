package models

import (
	"time"
)

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Username  string `gorm:"uniqueIndex;not null"`
	Password  string `gorm:"not null"`
	Role      string `gorm:"not null"` // author,editor,admin
	CreatedAt time.Time
	UpdatedAt time.Time
	Articles  []Article `gorm:"foreignKey:AuthorID"` // User has many Articles
}

type Article struct {
	ID                        uint             `gorm:"primaryKey"`
	AuthorID                  uint             `gorm:"not null;index"` // FK to User
	Author                    User             // belongs to User
	CurrentPublishedVersionID *uint            `gorm:"index"` // FK to ArticleVersion
	CurrentPublishedVersion   *ArticleVersion  // belongs to ArticleVersion
	Versions                  []ArticleVersion // Article has many ArticleVersions
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

type ArticleVersion struct {
	ID          uint    `gorm:"primaryKey"`
	ArticleID   uint    `gorm:"not null;index"` // FK to Article
	Article     Article // belongs to Article
	Version     int     `gorm:"not null"`
	Title       string
	Content     string `gorm:"type:text"`
	Status      string `gorm:"not null"` // draft, published, archived
	Tags        []Tag  `gorm:"many2many:article_version_tags"`
	Score       float64
	CreatedAt   time.Time
	PublishedAt *time.Time
}

type Tag struct {
	ID            uint   `gorm:"primaryKey"`
	Name          string `gorm:"uniqueIndex;not null"`
	UsageCount    int
	TrendingScore float64
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Versions      []ArticleVersion `gorm:"many2many:article_version_tags"`
}
