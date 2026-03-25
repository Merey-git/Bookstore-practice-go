package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
	"strconv"
)

var books []models.Book
var bookNextID = 1

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func GetBooks(w http.ResponseWriter, r *http.Request) {
	categoryParam := r.URL.Query().Get("category")
	pageParam := r.URL.Query().Get("page")
	page := 1
	if pageParam != "" {
		page, _ = strconv.Atoi(pageParam)
	}
	pageSize := 2

	var filtered []models.Book
	for _, b := range books {
		if categoryParam == "" || strconv.Itoa(b.CategoryID) == categoryParam {
			filtered = append(filtered, b)
		}
	}

	start := (page - 1) * pageSize
	if start >= len(filtered) {
		writeJSON(w, http.StatusOK, []models.Book{})
		return
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	writeJSON(w, http.StatusOK, filtered[start:end])
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid input"})
		return
	}
	if book.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Title is required"})
		return
	}
	if book.Price <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Price must be greater than 0"})
		return
	}
	book.ID = bookNextID
	bookNextID++
	books = append(books, book)
	writeJSON(w, http.StatusCreated, book)
}

func GetBookByID(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
		return
	}
	for _, b := range books {
		if b.ID == id {
			writeJSON(w, http.StatusOK, b)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Book not found"})
}

func UpdateBook(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
		return
	}
	var updated models.Book
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid input"})
		return
	}
	if updated.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Title is required"})
		return
	}
	if updated.Price <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Price must be greater than 0"})
		return
	}
	for i, b := range books {
		if b.ID == id {
			updated.ID = id
			books[i] = updated
			writeJSON(w, http.StatusOK, updated)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Book not found"})
}

func DeleteBook(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid ID"})
		return
	}
	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			writeJSON(w, http.StatusOK, map[string]string{"message": "Book deleted"})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "Book not found"})
}
