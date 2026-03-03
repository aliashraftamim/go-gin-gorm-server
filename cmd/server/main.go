package main

import (
	"go-gin-server/internal/configs"
	"go-gin-server/internal/models"
	"go-gin-server/internal/modules/post"
	"go-gin-server/internal/modules/user"
	"go-gin-server/internal/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(".env file load failed")
	}

	configs.ConnectDB()

	configs.DB.AutoMigrate(
		&models.User{},
		&models.Post{},
	)

	// ✅ Wire up here
	userRepo := user.NewUserRepository(configs.DB)
	userService := user.NewUserService(userRepo)
	userHandler := user.NewUserHandler(userService)

	postRepo := post.NewPostRepo(configs.DB)
	postService := post.NewPostService(postRepo)
	postHandler := post.NewPostHandler(postService)

	router := gin.Default()
	routes.SetupRoutes(router, userHandler, postHandler)

	router.Run(":8080")
}
