package handlers

import (
	"bookstore/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

var categories []models.Category
var categoryNextID = 1

func GetCategories(c *gin.Context) {
	c.JSON(http.StatusOK, categories)
}

func CreateCategory(c *gin.Context) {
	var category models.Category
	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if category.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}
	category.ID = categoryNextID
	categoryNextID++
	categories = append(categories, category)
	c.JSON(http.StatusCreated, category)
}
