package domains

import (
	"context"

	"github.com/go-shiori/shiori/internal/clients"
	"github.com/go-shiori/shiori/internal/model"
)

type bookmarksDomain struct {
	client *clients.BookmarksClient
}

// NewBookmarksDomain creates a new bookmarks domain that uses external service
func NewBookmarksDomain(deps model.Dependencies) model.BookmarksDomain {
	// TODO: Get the bookmarks service URL from configuration
	client := clients.NewBookmarksClient("http://localhost:8081")
	return &bookmarksDomain{
		client: client,
	}
}

func (d *bookmarksDomain) GetBookmark(ctx context.Context, id model.DBID) (*model.BookmarkDTO, error) {
	return d.client.GetBookmark(ctx, int(id))
}

func (d *bookmarksDomain) UpdateBookmarkCache(ctx context.Context, bookmark model.BookmarkDTO, keepMetadata bool, skipExist bool) (*model.BookmarkDTO, error) {
	return d.client.UpdateBookmarkCache(ctx, bookmark, keepMetadata, skipExist)
}

func (d *bookmarksDomain) BookmarkExists(ctx context.Context, id int) (bool, error) {
	return d.client.BookmarkExists(ctx, id)
}

func (d *bookmarksDomain) GetBookmarks(ctx context.Context, opts model.DBGetBookmarksOptions) ([]model.BookmarkDTO, error) {
	return d.client.GetBookmarks(ctx, opts)
}

func (d *bookmarksDomain) SaveBookmarks(ctx context.Context, create bool, bookmarks ...model.BookmarkDTO) ([]model.BookmarkDTO, error) {
	return d.client.SaveBookmarks(ctx, create, bookmarks...)
}

func (d *bookmarksDomain) DeleteBookmarks(ctx context.Context, ids ...int) error {
	return d.client.DeleteBookmarks(ctx, ids...)
}
