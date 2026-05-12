package main

import (
	"go-postgres-crud/config"
	"go-postgres-crud/models"
	"go-postgres-crud/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(&models.User{})

	routes.SetupRoutes(router)

	router.Run(":8080")
}