package handlers

import (
	"bookstore/database"
	"bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetFavorites(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize := 5

	var favorites []models.FavoriteBook
	database.DB.Where("user_id = ?", userID).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&favorites)

	var bookIDs []uint
	for _, f := range favorites {
		bookIDs = append(bookIDs, f.BookID)
	}

	var books []models.Book
	if len(bookIDs) > 0 {
		database.DB.Where("id IN ?", bookIDs).Find(&books)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": books,
		"page": page,
	})
}

func AddToFavorites(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	bookID, err := strconv.Atoi(c.Param("bookId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	var book models.Book
	if err := database.DB.First(&book, bookID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	var existing models.FavoriteBook
	if err := database.DB.Where("user_id = ? AND book_id = ?", userID, bookID).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Book already in favorites"})
		return
	}

	favorite := models.FavoriteBook{
		UserID: userID,
		BookID: uint(bookID),
	}
	database.DB.Create(&favorite)
	c.JSON(http.StatusOK, gin.H{"message": "Book added to favorites"})
}

func RemoveFromFavorites(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	bookID, err := strconv.Atoi(c.Param("bookId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	result := database.DB.Where("user_id = ? AND book_id = ?", userID, bookID).Delete(&models.FavoriteBook{})
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not in favorites"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book removed from favorites"})
}
