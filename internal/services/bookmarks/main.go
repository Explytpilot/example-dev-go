package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-shiori/shiori/internal/model"
)

type BookmarksService struct {
	// deps model.Dependencies // Commented out for compilation
}

func NewBookmarksService() *BookmarksService {
	return &BookmarksService{}
}

func (s *BookmarksService) handleGetBookmark(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/bookmarks/")
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	// Mock implementation for compilation
	bookmark := model.BookmarkDTO{
		ID:    id,
		Title: "Test Bookmark",
		URL:   "https://example.com",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookmark)
}

func main() {
	service := NewBookmarksService()

	// Register routes
	http.HandleFunc("/bookmarks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			service.handleGetBookmark(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Start server
	port := ":8081"
	log.Printf("Bookmarks service starting on port %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}