package model

import "time"

// BookmarkDTO represents a bookmark data transfer object
// This is a minimal version for the external bookmarks service client
type BookmarkDTO struct {
	ID            int       `json:"id" db:"id"`
	URL           string    `json:"url" db:"url"`
	Title         string    `json:"title" db:"title"`
	Excerpt       string    `json:"excerpt" db:"excerpt"`
	Author        string    `json:"author" db:"author"`
	Public        int       `json:"public" db:"public"`
	Content       string    `json:"content" db:"content"`
	HTML          string    `json:"html" db:"html"`
	Modified      time.Time `json:"modified" db:"modified"`
	ModifiedAt    time.Time `json:"modified_at" db:"modified_at"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	HasEbook      bool      `json:"has_ebook"`
	HasArchive    bool      `json:"has_archive"`
	HasContent    bool      `json:"has_content"`
	ImageURL      string    `json:"image_url" db:"image_url"`
	CreateEbook   bool      `json:"create_ebook"`
	CreateArchive bool      `json:"create_archive"`
	Tags          []TagDTO  `json:"tags"`
}

// Bookmark represents the core bookmark entity
// This is a minimal version for compatibility
type Bookmark struct {
	ID         int       `db:"id"`
	URL        string    `db:"url"`
	Title      string    `db:"title"`
	Excerpt    string    `db:"excerpt"`
	Author     string    `db:"author"`
	Public     int       `db:"public"`
	Content    string    `db:"content"`
	HTML       string    `db:"html"`
	Modified   time.Time `db:"modified"`
	ModifiedAt time.Time `db:"modified_at"`
	CreatedAt  time.Time `db:"created_at"`
	ImageURL   string    `db:"image_url"`
	HasContent bool      `db:"has_content"`
}

// GetThumbnailPath returns the path to the bookmark thumbnail
func GetThumbnailPath(bookmark *BookmarkDTO) string {
	return ""
}

// GetArchivePath returns the path to the bookmark archive
func GetArchivePath(bookmark *BookmarkDTO) string {
	return ""
}

// GetEbookPath returns the path to the bookmark ebook
func GetEbookPath(bookmark *BookmarkDTO) string {
	return ""
}
