package main

import (
	"bookstore/database"
	"bookstore/handlers"
	"bookstore/middleware"
	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	database.DB.AutoMigrate(
		&models.User{},
		&models.Author{},
		&models.Category{},
		&models.Book{},
		&models.FavoriteBook{},
	)

	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/books", handlers.GetBooks)
		protected.POST("/books", handlers.CreateBook)
		protected.GET("/books/favorites", handlers.GetFavorites)
		protected.GET("/books/:id", handlers.GetBookByID)
		protected.PUT("/books/:id", handlers.UpdateBook)
		protected.DELETE("/books/:id", handlers.DeleteBook)

		protected.PUT("/favorites/:bookId", handlers.AddToFavorites)
		protected.DELETE("/favorites/:bookId", handlers.RemoveFromFavorites)

		protected.GET("/authors", handlers.GetAuthors)
		protected.POST("/authors", handlers.CreateAuthor)

		protected.GET("/categories", handlers.GetCategories)
		protected.POST("/categories", handlers.CreateCategory)
	}

	r.Run(":8080")
}
