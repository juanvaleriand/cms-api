package controllers

import (
	"cms-api/models"
	"cms-api/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Name string `json:"name"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.Name == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		tag := models.Tag{Name: req.Name}
		if err := db.Create(&tag).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tag exists"})
			return
		}
		c.JSON(http.StatusCreated, tag)
	}
}

func ListTags(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tags []models.Tag
		db.Find(&tags)
		for i := range tags {
			tags[i].TrendingScore = utils.ComputeTrendingScore(&tags[i], db)
		}
		c.JSON(http.StatusOK, tags)
	}
}

func GetTag(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var tag models.Tag
		if err := db.First(&tag, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		tag.TrendingScore = utils.ComputeTrendingScore(&tag, db)
		c.JSON(http.StatusOK, tag)
	}
}
