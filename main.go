package main

import (
	"os"

	"digital-library-api/config"
	"digital-library-api/controllers"
	"digital-library-api/middleware"
	"digital-library-api/repositories"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	// Inisialisasi Repositories
	bookRepo := repositories.NewBookRepository()
	userRepo := repositories.NewUserRepository()
	loanRepo := repositories.NewLoanRepository()

	// Inisialisasi Controllers
	bookController := controllers.NewBookController(bookRepo)
	authController := controllers.NewAuthController(userRepo)
	loanController := controllers.NewLoanController(loanRepo)

	r := gin.Default()

	api := r.Group("/api/v1")
	{
		// Auth Routes (Public)
		api.POST("/auth/register", authController.Register)
		api.POST("/auth/login", authController.Login)

		// Book Routes (Public)
		api.GET("/books", bookController.GetBooks)

		// Protected Routes (Membutuhkan Login / JWT Token)
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/books", bookController.CreateBook)
			protected.POST("/loans", loanController.BorrowBook)
			protected.PUT("/loans/:id/return", loanController.ReturnBook)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	r.Run(":" + port)
}