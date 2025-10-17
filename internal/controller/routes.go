package controller

import (
	"myProjects/internal/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func RunServer() error {
	router := gin.Default()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/", Ping)

	authG := router.Group("/auth")
	{
		authG.POST("/sign-up", CreateUserHandler)
		authG.POST("/sign-in", AuthenticateHandler)
	}

	userG := router.Group("/users", middleware.CheckUserAuthentication)
	{
		userG.GET("", GetAllUsersHandler)
		userG.GET("/:id", GetUserByIDHandler)
		userG.PUT("", UpdateUserHandler)
		userG.DELETE("/:id", DeleteUserHandler)
	}
	return router.Run(":8080")
}

func Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Server is up and running"})
}
