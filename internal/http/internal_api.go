package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-shiori/shiori/internal/model"
)

// InternalAPIServer provides internal HTTP endpoints for inter-service communication
type InternalAPIServer struct {
	deps model.Dependencies
	mux  *http.ServeMux
}

func NewInternalAPIServer(deps model.Dependencies) *InternalAPIServer {
	server := &InternalAPIServer{
		deps: deps,
		mux:  http.NewServeMux(),
	}
	server.setupRoutes()
	return server
}

func (s *InternalAPIServer) setupRoutes() {
	// Storage endpoints
	s.mux.HandleFunc("GET /internal/storage/exists", s.handleStorageFileExists)
	s.mux.HandleFunc("POST /internal/storage/write", s.handleStorageWriteFile)

	// Auth endpoints
	s.mux.HandleFunc("POST /internal/auth/validate", s.handleAuthValidateToken)
	s.mux.HandleFunc("POST /internal/auth/create-token", s.handleAuthCreateToken)

	// Tags endpoints
	s.mux.HandleFunc("GET /internal/tags", s.handleTagsList)
	s.mux.HandleFunc("GET /internal/tags/{id}", s.handleTagsGet)
	s.mux.HandleFunc("POST /internal/tags", s.handleTagsCreate)

	// Database endpoints for direct DB access
	s.mux.HandleFunc("GET /internal/db/bookmarks/{id}", s.handleDBGetBookmark)
	s.mux.HandleFunc("POST /internal/db/bookmarks", s.handleDBSaveBookmark)
}

// Storage handlers
func (s *InternalAPIServer) handleStorageFileExists(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if path == "" {
		http.Error(w, "path parameter required", http.StatusBadRequest)
		return
	}

	exists := s.deps.Domains().Storage().FileExists(path)

	response := map[string]bool{"exists": exists}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *InternalAPIServer) handleStorageWriteFile(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Path string `json:"path"`
		Data []byte `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if err := s.deps.Domains().Storage().WriteData(payload.Path, payload.Data); err != nil {
		http.Error(w, fmt.Sprintf("Failed to write file: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// Auth handlers
func (s *InternalAPIServer) handleAuthValidateToken(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Token string `json:"token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	account, err := s.deps.Domains().Auth().CheckToken(r.Context(), payload.Token)
	if err != nil {
		http.Error(w, fmt.Sprintf("Token validation failed: %v", err), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

func (s *InternalAPIServer) handleAuthCreateToken(w http.ResponseWriter, r *http.Request) {
	// Mock implementation for compilation
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": "mock-token"})
}

// Tags handlers
func (s *InternalAPIServer) handleTagsList(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters for ListTagsOptions
	opts := model.ListTagsOptions{} // Default options

	tags, err := s.deps.Domains().Tags().ListTags(r.Context(), opts)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list tags: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tags)
}

func (s *InternalAPIServer) handleTagsGet(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/internal/tags/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid tag ID", http.StatusBadRequest)
		return
	}

	tag, err := s.deps.Domains().Tags().GetTag(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get tag: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tag)
}

func (s *InternalAPIServer) handleTagsCreate(w http.ResponseWriter, r *http.Request) {
	var tag model.TagDTO
	if err := json.NewDecoder(r.Body).Decode(&tag); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	createdTag, err := s.deps.Domains().Tags().CreateTag(r.Context(), tag)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to create tag: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdTag)
}

// Database handlers for direct DB access
func (s *InternalAPIServer) handleDBGetBookmark(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/internal/db/bookmarks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid bookmark ID", http.StatusBadRequest)
		return
	}

	bookmark, exists, err := s.deps.Database().GetBookmark(r.Context(), id, "")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get bookmark: %v", err), http.StatusInternalServerError)
		return
	}

	if !exists {
		http.Error(w, "Bookmark not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookmark)
}

func (s *InternalAPIServer) handleDBSaveBookmark(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Bookmarks []model.BookmarkDTO `json:"bookmarks"`
		Update    bool                `json:"update"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	savedBookmarks, err := s.deps.Domains().Bookmarks().SaveBookmarks(r.Context(), payload.Update, payload.Bookmarks...)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to save bookmarks: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(savedBookmarks)
}

func (s *InternalAPIServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
