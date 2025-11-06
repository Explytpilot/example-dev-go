package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-shiori/shiori/internal/model"
)

type BookmarksService struct {
	// In real implementation, this would have database connection
	// For now, using in-memory storage for demo
	bookmarks map[int]model.BookmarkDTO
	nextID    int
}

func NewBookmarksService() *BookmarksService {
	return &BookmarksService{
		bookmarks: make(map[int]model.BookmarkDTO),
		nextID:    1,
	}
}

func (s *BookmarksService) handleGetBookmark(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/bookmarks/")
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	bookmark, exists := s.bookmarks[id]
	if !exists {
		http.Error(w, "Bookmark not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookmark)
}

func (s *BookmarksService) handleGetBookmarks(w http.ResponseWriter, r *http.Request) {
	// In real implementation, this would support filtering and pagination
	bookmarks := make([]model.BookmarkDTO, 0, len(s.bookmarks))
	for _, bookmark := range s.bookmarks {
		bookmarks = append(bookmarks, bookmark)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookmarks)
}

func (s *BookmarksService) handleSaveBookmarks(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Create    bool                `json:"create"`
		Bookmarks []model.BookmarkDTO `json:"bookmarks"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var savedBookmarks []model.BookmarkDTO
	for _, bookmark := range payload.Bookmarks {
		if payload.Create || bookmark.ID == 0 {
			bookmark.ID = s.nextID
			s.nextID++
			bookmark.CreatedAt = time.Now()
		}
		bookmark.ModifiedAt = time.Now()
		s.bookmarks[bookmark.ID] = bookmark
		savedBookmarks = append(savedBookmarks, bookmark)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(savedBookmarks)
}

func (s *BookmarksService) handleDeleteBookmarks(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		IDs []int `json:"ids"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	for _, id := range payload.IDs {
		delete(s.bookmarks, id)
	}

	w.WriteHeader(http.StatusOK)
}

func (s *BookmarksService) handleBookmarkExists(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/bookmarks/")
	path = strings.TrimSuffix(path, "/exists")
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	_, exists := s.bookmarks[id]
	if exists {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *BookmarksService) handleUpdateCache(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Bookmark     model.BookmarkDTO `json:"bookmark"`
		KeepMetadata bool              `json:"keep_metadata"`
		SkipExist    bool              `json:"skip_exist"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Mock cache update - in real implementation this would update content
	bookmark := payload.Bookmark
	bookmark.ModifiedAt = time.Now()
	s.bookmarks[bookmark.ID] = bookmark

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookmark)
}

func main() {
	service := NewBookmarksService()

	// Register routes
	http.HandleFunc("/bookmarks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			service.handleGetBookmarks(w, r)
		case http.MethodPost:
			service.handleSaveBookmarks(w, r)
		case http.MethodDelete:
			service.handleDeleteBookmarks(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/bookmarks/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/exists") {
			if r.Method == http.MethodHead {
				service.handleBookmarkExists(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

		if strings.HasSuffix(r.URL.Path, "/cache") {
			if r.Method == http.MethodPut {
				service.handleUpdateCache(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
			return
		}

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
