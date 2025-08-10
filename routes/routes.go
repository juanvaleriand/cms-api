package routes

import (
	"cms-api/controllers"
	"cms-api/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// Public auth
	r.POST("/register", controllers.Register(db))
	r.POST("/login", controllers.Login(db))

	// Public article listing and tag endpoints
	r.GET("/articles", controllers.ListArticles(db))
	r.GET("/articles/:id", controllers.GetArticle(db))
	r.GET("/articles/:id/versions", controllers.ListArticleVersions(db))
	r.GET("/articles/:id/versions/:version_id", controllers.GetArticleVersion(db))
	r.GET("/tags", controllers.ListTags(db))
	r.GET("/tags/:id", controllers.GetTag(db))

	// Authenticated routes
	auth := r.Group("/", middleware.JWTAuth())
	{
		// Profile
		auth.GET("/profile", controllers.Profile(db))

		// Article CRUD
		auth.POST("/articles", controllers.CreateArticle(db))
		auth.DELETE("/articles/:id", controllers.DeleteArticle(db))

		// Article versions
		auth.POST("/articles/:id/versions", controllers.CreateArticleVersion(db))
		auth.PATCH("/articles/:id/versions/:version_id/status", controllers.ChangeVersionStatus(db))

		// Tags
		auth.POST("/tags", controllers.CreateTag(db))
	}

	return r
}
