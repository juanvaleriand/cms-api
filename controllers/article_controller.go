package controllers

import (
	"cms-api/models"
	"cms-api/utils"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateArticle(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Title   string   `json:"title"`
			Content string   `json:"content"`
			Tags    []string `json:"tags"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		authorID := c.GetUint("user_id")
		tx := db.Begin()
		article := models.Article{AuthorID: authorID}
		if err := tx.Create(&article).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "create article fail"})
			return
		}
		// Tag handling
		var tags []models.Tag
		for _, tagName := range req.Tags {
			tagName = strings.TrimSpace(tagName)
			if tagName == "" {
				continue
			}
			var tag models.Tag
			if err := tx.Where("name = ?", tagName).First(&tag).Error; err != nil {
				tag = models.Tag{Name: tagName}
				tx.Create(&tag)
			}
			tags = append(tags, tag)
		}
		// Version
		av := models.ArticleVersion{
			ArticleID: article.ID,
			Version:   1,
			Title:     req.Title,
			Content:   req.Content,
			Status:    "draft",
			Tags:      tags,
		}
		if err := tx.Create(&av).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "create version fail"})
			return
		}
		article.Versions = append(article.Versions, av)
		tx.Commit()
		c.JSON(http.StatusCreated, gin.H{
			"article_id": article.ID,
			"draft_version": gin.H{
				"version": av.Version,
				"title":   av.Title,
				"content": av.Content,
				"tags":    req.Tags,
				"status":  av.Status,
			},
		})
	}
}

func ListArticles(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var articles []models.Article
		var articleIDs []uint
		var total int64
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		offset := (page - 1) * limit
		status := c.Query("status")
		authorID := c.Query("author_id")
		tagID := c.Query("tag_id")
		q := db.Model(&models.Article{})
		if authorID != "" {
			q = q.Where("author_id = ?", authorID)
		}
		if err := q.Count(&total).Offset(offset).Limit(limit).Find(&articles).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
			return
		}
		for _, a := range articles {
			articleIDs = append(articleIDs, a.ID)
		}
		// For each article, get latest published/draft version and tags
		var versions []models.ArticleVersion
		qv := db.Model(&models.ArticleVersion{})
		if status != "" {
			qv = qv.Where("status = ?", status)
		}
		if len(articleIDs) > 0 {
			qv = qv.Where("article_id IN ?", articleIDs)
		}
		if tagID != "" {
			qv = qv.Joins("join article_version_tags on article_versions.id = article_version_tags.article_version_id").
				Where("article_version_tags.tag_id = ?", tagID)
		}
		qv.Find(&versions)
		c.JSON(http.StatusOK, gin.H{"data": articles, "total": total})
	}
}

// GET /articles/:id
func GetArticle(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var article models.Article
		if err := db.Preload("Author").
			Preload("Versions.Tags").
			First(&article, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
		// Ambil versi published & versi terakhir (max version)
		var published, latest models.ArticleVersion
		db.Preload("Tags").Where("article_id=? AND status = ?", article.ID, "published").Order("version desc").First(&published)
		db.Preload("Tags").Where("article_id=?", article.ID).Order("version desc").First(&latest)

		userRole := c.GetString("role")
		userID := c.GetUint("user_id")
		// Published: public. Draft/archived: hanya author/editor/admin
		if published.ID == 0 && (userRole != "editor" && userRole != "admin" && userID != article.AuthorID) {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"id":                article.ID,
			"author":            article.Author.Username,
			"created_at":        article.CreatedAt,
			"updated_at":        article.UpdatedAt,
			"published_version": published,
			"latest_version":    latest,
		})
	}
}

// POST /articles/:id/versions
func CreateArticleVersion(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		articleID := c.Param("id")
		var req struct {
			Title   string   `json:"title"`
			Content string   `json:"content"`
			Tags    []string `json:"tags"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		var article models.Article
		if err := db.First(&article, articleID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
		// Role check
		userRole := c.GetString("role")
		userID := c.GetUint("user_id")
		if userID != article.AuthorID && userRole != "editor" && userRole != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		// Get current max version
		var maxVer int
		db.Model(&models.ArticleVersion{}).Where("article_id = ?", articleID).Select("MAX(version)").Scan(&maxVer)

		// Tag handling
		var tags []models.Tag
		for _, tagName := range req.Tags {
			tagName = strings.TrimSpace(tagName)
			if tagName == "" {
				continue
			}
			var tag models.Tag
			if err := db.Where("name = ?", tagName).First(&tag).Error; err != nil {
				tag = models.Tag{Name: tagName}
				db.Create(&tag)
			}
			tags = append(tags, tag)
		}
		// Relationship score
		var tagIDs []uint
		for _, t := range tags {
			tagIDs = append(tagIDs, t.ID)
		}
		score := utils.ComputeArticleTagRelationshipScore(tagIDs, db)

		av := models.ArticleVersion{
			ArticleID: article.ID,
			Version:   maxVer + 1,
			Title:     req.Title,
			Content:   req.Content,
			Status:    "draft",
			Tags:      tags,
			Score:     score,
		}
		if err := db.Create(&av).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "create version fail"})
			return
		}
		c.JSON(http.StatusCreated, av)
	}
}

// DELETE /articles/:id
func DeleteArticle(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		articleID := c.Param("id")
		var article models.Article
		if err := db.First(&article, articleID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
			return
		}
		// Role & author check
		userRole := c.GetString("role")
		userID := c.GetUint("user_id")
		if userRole != "admin" && userID != article.AuthorID && userRole != "editor" {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		if err := db.Where("article_id = ?", articleID).Delete(&models.ArticleVersion{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "fail delete versions"})
			return
		}
		if err := db.Delete(&article).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "fail delete article"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"deleted": true})
	}
}

// PATCH /articles/:id/versions/:version_id/status
func ChangeVersionStatus(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		articleID := c.Param("id")
		versionID := c.Param("version_id")
		var req struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		validStatus := map[string]bool{"draft": true, "published": true, "archived": true}
		if !validStatus[req.Status] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
			return
		}
		var av models.ArticleVersion
		if err := db.Where("article_id=? AND id=?", articleID, versionID).First(&av).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "version not found"})
			return
		}
		// Role check
		userRole := c.GetString("role")
		userID := c.GetUint("user_id")
		var article models.Article
		db.First(&article, articleID)
		if userRole != "admin" && userRole != "editor" && userID != article.AuthorID {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		// Logic: jika publish, unpublish versi lain
		if req.Status == "published" {
			db.Model(&models.ArticleVersion{}).Where("article_id = ? AND status = ?", articleID, "published").Updates(map[string]interface{}{"status": "archived"})
			now := time.Now()
			av.PublishedAt = &now
			// Update current published version in Article
			db.Model(&models.Article{}).Where("id = ?", articleID).Update("current_published_version_id", av.ID)
		}
		av.Status = req.Status
		db.Save(&av)
		c.JSON(http.StatusOK, av)
	}
}

// GET /articles/:id/versions
func ListArticleVersions(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		articleID := c.Param("id")
		var versions []models.ArticleVersion
		if err := db.Preload("Tags").Where("article_id = ?", articleID).Order("version desc").Find(&versions).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
			return
		}
		c.JSON(http.StatusOK, versions)
	}
}

// GET /articles/:id/versions/:version_id
func GetArticleVersion(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		articleID := c.Param("id")
		versionID := c.Param("version_id")
		var av models.ArticleVersion
		if err := db.Preload("Tags").Where("article_id = ? AND id = ?", articleID, versionID).First(&av).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusOK, av)
	}
}
