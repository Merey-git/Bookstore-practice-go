package handlers

import (
	"bookstore/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

var authors []models.Author
var authorNextID = 1

func GetAuthors(c *gin.Context) {
	c.JSON(http.StatusOK, authors)
}

func CreateAuthor(c *gin.Context) {
	var author models.Author
	if err := c.ShouldBindJSON(&author); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	if author.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}
	author.ID = authorNextID
	authorNextID++
	authors = append(authors, author)
	c.JSON(http.StatusCreated, author)
}
