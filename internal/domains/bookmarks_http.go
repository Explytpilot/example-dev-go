package domains

import (
	"context"
	"fmt"

	"github.com/go-shiori/shiori/internal/clients"
	"github.com/go-shiori/shiori/internal/core"
	"github.com/go-shiori/shiori/internal/model"
)

// BookmarksHTTPDomain implements BookmarksDomain through HTTP calls
type BookmarksHTTPDomain struct {
	deps   model.Dependencies
	client *clients.InternalClient
}

func NewBookmarksHTTPDomain(deps model.Dependencies, client *clients.InternalClient) *BookmarksHTTPDomain {
	return &BookmarksHTTPDomain{
		deps:   deps,
		client: client,
	}
}

func (d *BookmarksHTTPDomain) HasEbook(b *model.BookmarkDTO) bool {
	ebookPath := model.GetEbookPath(b)
	// Use HTTP call instead of direct storage access
	exists, err := d.client.StorageFileExists(context.Background(), ebookPath)
	if err != nil {
		// Return false on HTTP error
		d.deps.Logger().Errorf("Failed to check ebook existence via HTTP: %v", err)
		return false
	}
	return exists
}

func (d *BookmarksHTTPDomain) HasArchive(b *model.BookmarkDTO) bool {
	archivePath := model.GetArchivePath(b)
	// Use HTTP call instead of direct storage access
	exists, err := d.client.StorageFileExists(context.Background(), archivePath)
	if err != nil {
		d.deps.Logger().Errorf("Failed to check archive existence via HTTP: %v", err)
		return false
	}
	return exists
}

func (d *BookmarksHTTPDomain) HasThumbnail(b *model.BookmarkDTO) bool {
	thumbnailPath := model.GetThumbnailPath(b)
	// Use HTTP call instead of direct storage access
	exists, err := d.client.StorageFileExists(context.Background(), thumbnailPath)
	if err != nil {
		d.deps.Logger().Errorf("Failed to check thumbnail existence via HTTP: %v", err)
		return false
	}
	return exists
}

func (d *BookmarksHTTPDomain) GetBookmark(ctx context.Context, id model.DBID) (*model.BookmarkDTO, error) {
	// Use HTTP call to database instead of direct access
	bookmark, exists, err := d.client.DBGetBookmark(ctx, int(id))
	if err != nil {
		return nil, fmt.Errorf("failed to get bookmark via HTTP: %w", err)
	}

	if !exists {
		return nil, model.ErrBookmarkNotFound
	}

	// Check file existence via HTTP
	bookmark.HasEbook = d.HasEbook(&bookmark)
	bookmark.HasArchive = d.HasArchive(&bookmark)

	return &bookmark, nil
}

func (d *BookmarksHTTPDomain) GetBookmarks(ctx context.Context, ids []int) ([]model.BookmarkDTO, error) {
	var bookmarks []model.BookmarkDTO
	for _, id := range ids {
		// Each request goes through HTTP
		bookmark, exists, err := d.client.DBGetBookmark(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("failed to get bookmark %d via HTTP: %w", id, err)
		}

		if !exists {
			continue // Skip non-existent bookmarks
		}

		// Check files via HTTP
		bookmark.HasEbook = d.HasEbook(&bookmark)
		bookmark.HasArchive = d.HasArchive(&bookmark)

		bookmarks = append(bookmarks, bookmark)
	}

	return bookmarks, nil
}

func (d *BookmarksHTTPDomain) UpdateBookmarkCache(ctx context.Context, bookmark model.BookmarkDTO, keepMetadata bool, skipExist bool) (*model.BookmarkDTO, error) {
	// Check if we should skip existing files
	if skipExist {
		ebookPath := model.GetEbookPath(&bookmark)
		// Use HTTP call to check file existence
		if exists, err := d.client.StorageFileExists(ctx, ebookPath); err == nil && exists {
			bookmark.CreateEbook = false
			bookmark.HasEbook = true
		}
	}

	// Download content (this remains as external HTTP request)
	content, contentType, err := core.DownloadBookmark(bookmark.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to download bookmark: %w", err)
	}
	defer content.Close()

	// Process bookmark
	request := core.ProcessRequest{
		DataDir:     d.deps.Config().Storage.DataDir,
		Bookmark:    bookmark,
		Content:     content,
		ContentType: contentType,
		KeepTitle:   keepMetadata,
		KeepExcerpt: keepMetadata,
	}

	processedBookmark, _, err := core.ProcessBookmark(d.deps, request)
	if err != nil {
		return nil, fmt.Errorf("failed to process bookmark: %w", err)
	}

	return &processedBookmark, nil
}

func (d *BookmarksHTTPDomain) BulkUpdateBookmarkTags(ctx context.Context, bookmarkIDs []int, tagIDs []int) error {
	if len(bookmarkIDs) == 0 {
		return nil
	}

	// We can still access DB directly for tag operations,
	// or create a separate HTTP endpoint for this operation
	err := d.deps.Database().BulkUpdateBookmarkTags(ctx, bookmarkIDs, tagIDs)
	if err != nil {
		return fmt.Errorf("failed to update bookmark tags: %w", err)
	}

	return nil
}

func (d *BookmarksHTTPDomain) AddTagToBookmark(ctx context.Context, bookmarkID int, tagID int) error {
	// Check bookmark existence via HTTP
	exists, err := d.BookmarkExists(ctx, bookmarkID)
	if err != nil {
		return fmt.Errorf("failed to check bookmark existence: %w", err)
	}

	if !exists {
		return model.ErrBookmarkNotFound
	}

	// Check tag existence via HTTP
	_, err = d.client.TagsGet(ctx, tagID)
	if err != nil {
		return fmt.Errorf("tag not found: %w", err)
	}

	// Add tag (can also be done via HTTP)
	err = d.deps.Database().AddTagToBookmark(ctx, bookmarkID, tagID)
	if err != nil {
		return fmt.Errorf("failed to add tag to bookmark: %w", err)
	}

	return nil
}

func (d *BookmarksHTTPDomain) RemoveTagFromBookmark(ctx context.Context, bookmarkID int, tagID int) error {
	// Similar to AddTagToBookmark, but with removal
	exists, err := d.BookmarkExists(ctx, bookmarkID)
	if err != nil {
		return fmt.Errorf("failed to check bookmark existence: %w", err)
	}

	if !exists {
		return model.ErrBookmarkNotFound
	}

	err = d.deps.Database().RemoveTagFromBookmark(ctx, bookmarkID, tagID)
	if err != nil {
		return fmt.Errorf("failed to remove tag from bookmark: %w", err)
	}

	return nil
}

func (d *BookmarksHTTPDomain) BookmarkExists(ctx context.Context, id int) (bool, error) {
	// Use HTTP call to check bookmark existence
	_, exists, err := d.client.DBGetBookmark(ctx, id)
	if err != nil {
		return false, fmt.Errorf("failed to check bookmark existence via HTTP: %w", err)
	}
	return exists, nil
}