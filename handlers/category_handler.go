package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

var categories []models.Category
var categoryNextID = 1

func GetCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	if category.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}
	category.ID = categoryNextID
	categoryNextID++
	categories = append(categories, category)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}
