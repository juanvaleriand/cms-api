package utils

import (
	"cms-api/models"
	"math"
	"time"

	"gorm.io/gorm"
)

func ComputeTrendingScore(tag *models.Tag, db *gorm.DB) float64 {
	ageDays := time.Since(tag.CreatedAt).Hours() / 24
	if ageDays < 1 {
		ageDays = 1
	}
	return float64(tag.UsageCount) / math.Sqrt(ageDays)
}

func ComputeArticleTagRelationshipScore(tagIDs []uint, db *gorm.DB) float64 {
	n := len(tagIDs)
	if n < 2 {
		return 0
	}
	var scores []float64
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			var together int64
			db.Table("article_version_tags as av1").
				Joins("join article_version_tags as av2 on av1.article_version_id = av2.article_version_id").
				Joins("join article_versions on article_versions.id = av1.article_version_id").
				Where("av1.tag_id = ? AND av2.tag_id = ? AND article_versions.status = ?", tagIDs[i], tagIDs[j], "published").
				Count(&together)
			var freqA, freqB int64
			db.Table("article_version_tags").
				Joins("join article_versions on article_versions.id = article_version_tags.article_version_id").
				Where("tag_id = ? AND article_versions.status = ?", tagIDs[i], "published").Count(&freqA)
			db.Table("article_version_tags").
				Joins("join article_versions on article_versions.id = article_version_tags.article_version_id").
				Where("tag_id = ? AND article_versions.status = ?", tagIDs[j], "published").Count(&freqB)
			if freqA > 0 && freqB > 0 {
				score := float64(together) / math.Sqrt(float64(freqA*freqB))
				scores = append(scores, score)
			}
		}
	}
	var sum float64
	for _, s := range scores {
		sum += s
	}
	return sum / float64(len(scores))
}
