package routes

import (
	"go-gin-server/internal/modules/post"
	"go-gin-server/internal/modules/user"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine,
	userHandler *user.UserHandler,
	postHandler *post.PostHandler,
) {
	api := router.Group("/api/v1")
	{
		setupUserRoutes(api, userHandler)
		setupPostRoutes(api, postHandler)
	}
}

func setupUserRoutes(rg *gin.RouterGroup, h *user.UserHandler) {
	users := rg.Group("/users")
	{
		users.POST("/sign-up", h.CreateUser)
		users.GET("/get-all-users", h.GetAll)
		// users.GET("/:id", h.GetUser)
		// users.PUT("/:id", h.UpdateUser)
		// users.DELETE("/:id", h.DeleteUser)
	}
}

func setupPostRoutes(rg *gin.RouterGroup, h *post.PostHandler) {
	posts := rg.Group("/posts")
	{
		posts.POST("/create", h.CreatePost)
		// posts.GET("", h.GetAllPosts)
		// posts.GET("/:id", h.GetPost)
		// posts.PUT("/:id", h.UpdatePost)
		// posts.DELETE("/:id", h.DeletePost)
	}
}
