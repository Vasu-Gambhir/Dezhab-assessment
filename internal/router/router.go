package router

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yourusername/go-blog/internal/config"
	"github.com/yourusername/go-blog/internal/handler"
	"github.com/yourusername/go-blog/internal/middleware"
	"github.com/yourusername/go-blog/internal/repository"
	"github.com/yourusername/go-blog/internal/service"
)

func Setup(cfg *config.Config, pool *pgxpool.Pool) *gin.Engine {
	gin.SetMode(cfg.Server.GinMode)

	r := gin.New()
	r.Use(middleware.RequestLogging())
	r.Use(middleware.ErrorRecovery())
	r.Use(middleware.CORS(cfg.App.CORSAllowedOrigins))
	r.Use(middleware.RateLimit(100, time.Minute)) // 100 requests per minute

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "go-blog",
		})
	})

	// Initialize layers
	// Repositories
	userRepo := repository.NewUserRepository(pool)
	categoryRepo := repository.NewCategoryRepository(pool)
	postRepo := repository.NewPostRepository(pool)
	commentRepo := repository.NewCommentRepository(pool)
	seoRepo := repository.NewSEORepository(pool)

	// Services
	authService := service.NewAuthService(userRepo, cfg.JWT)
	userService := service.NewUserService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	postService := service.NewPostService(postRepo, categoryRepo)
	commentService := service.NewCommentService(commentRepo, postRepo)
	searchService := service.NewSearchService(postRepo)
	seoService := service.NewSEOService(seoRepo, postRepo, cfg.OpenAI)

	// Handlers
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	postHandler := handler.NewPostHandler(postService, seoService)
	commentHandler := handler.NewCommentHandler(commentService)
	searchHandler := handler.NewSearchHandler(searchService)
	seoHandler := handler.NewSEOHandler(seoService)

	// Auth middleware
	authMw := middleware.Auth(cfg.JWT.Secret)
	adminOnly := middleware.RequireRole("admin")
	authorOrAdmin := middleware.RequireRole("admin", "author")

	// API routes
	api := r.Group("/api/v1")
	{
		// Auth (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)
		}

		// Users
		users := api.Group("/users")
		{
			users.GET("/me", authMw, userHandler.GetMe)
			users.PUT("/me", authMw, userHandler.UpdateMe)
			users.GET("", authMw, adminOnly, userHandler.ListUsers)
			users.GET("/:id", authMw, adminOnly, userHandler.GetUser)
			users.PUT("/:id/role", authMw, adminOnly, userHandler.UpdateUserRole)
			users.PUT("/:id/deactivate", authMw, adminOnly, userHandler.DeactivateUser)
			users.PUT("/:id/activate", authMw, adminOnly, userHandler.ActivateUser)
		}

		// Categories
		categories := api.Group("/categories")
		{
			categories.GET("", categoryHandler.ListCategories)
			categories.GET("/:id", categoryHandler.GetCategory)
			categories.POST("", authMw, adminOnly, categoryHandler.CreateCategory)
			categories.PUT("/:id", authMw, adminOnly, categoryHandler.UpdateCategory)
			categories.DELETE("/:id", authMw, adminOnly, categoryHandler.DeleteCategory)
		}

		// Posts
		posts := api.Group("/posts")
		{
			posts.GET("", postHandler.ListPublishedPosts)
			posts.GET("/:id", postHandler.GetPost)
			posts.GET("/slug/:slug", postHandler.GetPostBySlug)
			posts.POST("", authMw, authorOrAdmin, postHandler.CreatePost)
			posts.PUT("/:id", authMw, authorOrAdmin, postHandler.UpdatePost)
			posts.DELETE("/:id", authMw, authorOrAdmin, postHandler.DeletePost)
			posts.PUT("/:id/publish", authMw, authorOrAdmin, postHandler.PublishPost)
			posts.PUT("/:id/archive", authMw, authorOrAdmin, postHandler.ArchivePost)
			posts.GET("/my/posts", authMw, authorOrAdmin, postHandler.ListMyPosts)
		}

		// Comments
		comments := api.Group("/comments")
		{
			comments.GET("/post/:postId", commentHandler.GetPostComments)
			comments.POST("", authMw, commentHandler.CreateComment)
			comments.PUT("/:id", authMw, commentHandler.UpdateComment)
			comments.DELETE("/:id", authMw, commentHandler.DeleteComment)
			comments.PUT("/:id/hide", authMw, adminOnly, commentHandler.HideComment)
			comments.PUT("/:id/unhide", authMw, adminOnly, commentHandler.UnhideComment)
		}

		// Search
		api.GET("/search", searchHandler.Search)

		// SEO
		seo := api.Group("/seo")
		{
			seo.GET("/:postId", seoHandler.GetSEO)
			seo.POST("/:postId/generate", authMw, authorOrAdmin, seoHandler.GenerateSEO)
			seo.PUT("/:postId", authMw, authorOrAdmin, seoHandler.UpdateSEO)
		}
	}

	return r
}
