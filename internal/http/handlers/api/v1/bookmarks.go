package api_v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/go-shiori/shiori/internal/http/middleware"
	"github.com/go-shiori/shiori/internal/http/response"
	"github.com/go-shiori/shiori/internal/model"
)

type updateCachePayload struct {
	Ids           []int `json:"ids"    validate:"required"`
	KeepMetadata  bool  `json:"keep_metadata"`
	CreateArchive bool  `json:"create_archive"`
	CreateEbook   bool  `json:"create_ebook"`
	SkipExist     bool  `json:"skip_exist"`
}

func (p *updateCachePayload) IsValid() error {
	if len(p.Ids) == 0 {
		return fmt.Errorf("id should not be empty")
	}
	for _, id := range p.Ids {
		if id <= 0 {
			return fmt.Errorf("id should not be 0 or negative")
		}
	}
	return nil
}

type readableResponseMessage struct {
	Content string `json:"content"`
	HTML    string `json:"html"`
}

// HandleBookmarkReadable returns the readable version of a bookmark
//
//	@Summary					Get readable version of bookmark.
//	@Tags						Auth
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Produce					json
//	@Success					200	{object}	readableResponseMessage
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Router						/api/v1/bookmarks/id/readable [get]
func HandleBookmarkReadable(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	bookmark, err := deps.Domains().Bookmarks().GetBookmark(c.Request().Context(), model.DBID(bookmarkID))
	if err != nil {
		response.SendError(c, http.StatusNotFound, "Bookmark not found")
		return
	}

	response.SendJSON(c, http.StatusOK, readableResponseMessage{
		Content: bookmark.Content,
		HTML:    bookmark.HTML,
	})
}

// HandleUpdateCache updates the cache and ebook for bookmarks
//
//	@Summary					Update Cache and Ebook on server.
//	@Tags						Auth
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						payload	body	updateCachePayload	true	"Update Cache Payload"
//	@Produce					json
//	@Success					200	{object}	model.BookmarkDTO
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Router						/api/v1/bookmarks/cache [put]
func HandleUpdateCache(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInAdmin(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	// Parse request payload
	var payload updateCachePayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := payload.IsValid(); err != nil {
		response.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Get bookmarks from database
	bookmarks, err := deps.Domains().Bookmarks().GetBookmarks(c.Request().Context(), payload.Ids)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to get bookmarks")
		return
	}

	if len(bookmarks) == 0 {
		response.SendError(c, http.StatusNotFound, "No bookmarks found")
		return
	}

	// Process bookmarks concurrently
	mx := sync.RWMutex{}
	wg := sync.WaitGroup{}
	chDone := make(chan struct{})
	chProblem := make(chan int, 10)
	semaphore := make(chan struct{}, 10)

	for i, book := range bookmarks {
		wg.Add(1)

		book.CreateArchive = payload.CreateArchive
		book.CreateEbook = payload.CreateEbook

		go func(i int, book model.BookmarkDTO) {
			defer wg.Done()
			defer func() { <-semaphore }()
			semaphore <- struct{}{}

			// Download and process bookmark
			updatedBook, err := deps.Domains().Bookmarks().UpdateBookmarkCache(c.Request().Context(), book, payload.KeepMetadata, payload.SkipExist)
			if err != nil {
				deps.Logger().WithError(err).Error("error updating bookmark cache")
				chProblem <- book.ID
				return
			}

			mx.Lock()
			bookmarks[i] = *updatedBook
			mx.Unlock()
		}(i, book)
	}

	// Collect problematic bookmarks
	idWithProblems := []int{}
	go func() {
		for {
			select {
			case <-chDone:
				return
			case id := <-chProblem:
				idWithProblems = append(idWithProblems, id)
			}
		}
	}()

	wg.Wait()
	close(chDone)

	response.SendJSON(c, http.StatusOK, bookmarks)
}

type bulkUpdateBookmarkTagsPayload struct {
	BookmarkIDs []int `json:"bookmark_ids" validate:"required"`
	TagIDs      []int `json:"tag_ids" validate:"required"`
}

func (p *bulkUpdateBookmarkTagsPayload) IsValid() error {
	if len(p.BookmarkIDs) == 0 {
		return fmt.Errorf("bookmark_ids should not be empty")
	}
	if len(p.TagIDs) == 0 {
		return fmt.Errorf("tag_ids should not be empty")
	}
	return nil
}

// HandleGetBookmarkTags gets the tags for a bookmark
//
//	@Summary					Get tags for a bookmark.
//	@Tags						Auth
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Produce					json
//	@Param						id	path		int	true	"Bookmark ID"
//	@Success					200	{array}		model.TagDTO
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					404	{object}	nil	"Bookmark not found"
//	@Router						/api/v1/bookmarks/{id}/tags [get]
func HandleGetBookmarkTags(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	// Check if bookmark exists
	exists, err := deps.Domains().Bookmarks().BookmarkExists(c.Request().Context(), bookmarkID)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to check if bookmark exists")
		return
	}
	if !exists {
		response.SendError(c, http.StatusNotFound, "Bookmark not found")
		return
	}

	// Get bookmark to retrieve its tags
	tags, err := deps.Domains().Tags().ListTags(c.Request().Context(), model.ListTagsOptions{
		BookmarkID: bookmarkID,
	})
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to get bookmark tags")
		return
	}

	response.SendJSON(c, http.StatusOK, tags)
}

// bookmarkTagPayload is used for both adding and removing tags from bookmarks
type bookmarkTagPayload struct {
	TagID int `json:"tag_id" validate:"required"`
}

func (p *bookmarkTagPayload) IsValid() error {
	if p.TagID <= 0 {
		return fmt.Errorf("tag_id should be a positive integer")
	}
	return nil
}

// HandleAddTagToBookmark adds a tag to a bookmark
//
//	@Summary					Add a tag to a bookmark.
//	@Tags						Auth
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						id		path	int					true	"Bookmark ID"
//	@Param						payload	body	bookmarkTagPayload	true	"Add Tag Payload"
//	@Produce					json
//	@Success					200	{object}	nil
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					404	{object}	nil	"Bookmark or tag not found"
//	@Router						/api/v1/bookmarks/{id}/tags [post]
func HandleAddTagToBookmark(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInAdmin(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	// Parse request payload
	var payload bookmarkTagPayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := payload.IsValid(); err != nil {
		response.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Add tag to bookmark
	err = deps.Domains().Bookmarks().AddTagToBookmark(c.Request().Context(), bookmarkID, payload.TagID)
	if err != nil {
		if errors.Is(err, model.ErrBookmarkNotFound) {
			response.SendError(c, http.StatusNotFound, "Bookmark not found")
			return
		}
		if errors.Is(err, model.ErrTagNotFound) {
			response.SendError(c, http.StatusNotFound, "Tag not found")
			return
		}
		response.SendError(c, http.StatusInternalServerError, "Failed to add tag to bookmark")
		return
	}

	response.SendJSON(c, http.StatusCreated, nil)
}

// HandleRemoveTagFromBookmark removes a tag from a bookmark
//
//	@Summary					Remove a tag from a bookmark.
//	@Tags						Auth
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						id		path	int					true	"Bookmark ID"
//	@Param						payload	body	bookmarkTagPayload	true	"Remove Tag Payload"
//	@Produce					json
//	@Success					200	{object}	nil
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					404	{object}	nil	"Bookmark not found"
//	@Router						/api/v1/bookmarks/{id}/tags [delete]
func HandleRemoveTagFromBookmark(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	// Parse request payload
	var payload bookmarkTagPayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := payload.IsValid(); err != nil {
		response.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Remove tag from bookmark
	err = deps.Domains().Bookmarks().RemoveTagFromBookmark(c.Request().Context(), bookmarkID, payload.TagID)
	if err != nil {
		if errors.Is(err, model.ErrBookmarkNotFound) {
			response.SendError(c, http.StatusNotFound, "Bookmark not found")
			return
		}
		if errors.Is(err, model.ErrTagNotFound) {
			response.SendError(c, http.StatusNotFound, "Tag not found")
			return
		}
		response.SendError(c, http.StatusInternalServerError, "Failed to remove tag from bookmark")
		return
	}

	response.SendJSON(c, http.StatusOK, nil)
}

// HandleBulkUpdateBookmarkTags updates the tags for multiple bookmarks
//
//	@Summary					Bulk update tags for multiple bookmarks.
//	@Tags						Auth
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						payload	body	bulkUpdateBookmarkTagsPayload	true	"Bulk Update Bookmark Tags Payload"
//	@Produce					json
//	@Success					200	{object}	[]model.BookmarkDTO
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					400	{object}	nil	"Invalid request payload"
//	@Failure					404	{object}	nil	"No bookmarks found"
//	@Router						/api/v1/bookmarks/bulk/tags [put]
func HandleBulkUpdateBookmarkTags(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	// Parse request payload
	var payload bulkUpdateBookmarkTagsPayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if err := payload.IsValid(); err != nil {
		response.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Use the domain method to update bookmark tags
	err := deps.Domains().Bookmarks().BulkUpdateBookmarkTags(c.Request().Context(), payload.BookmarkIDs, payload.TagIDs)
	if err != nil {
		if errors.Is(err, model.ErrBookmarkNotFound) {
			response.SendError(c, http.StatusNotFound, "No bookmarks found")
			return
		}
		response.SendError(c, http.StatusInternalServerError, "Failed to update bookmarks")
	return
	}

	response.SendJSON(c, http.StatusOK, nil)
}

// Payload structures for bookmark operations
type createBookmarkPayload struct {
	URL           string   `json:"url" validate:"required,url"`
	Title         string   `json:"title"`
	Excerpt       string   `json:"excerpt"`
	Author        string   `json:"author"`
	Public        int      `json:"public"`
	Tags          []string `json:"tags"`
	CreateArchive bool     `json:"create_archive"`
	CreateEbook   bool     `json:"create_ebook"`
}

type updateBookmarkPayload struct {
	URL           string   `json:"url" validate:"required,url"`
	Title         string   `json:"title"`
	Excerpt       string   `json:"excerpt"`
	Author        string   `json:"author"`
	Public        int      `json:"public"`
	Tags          []string `json:"tags"`
	CreateArchive bool     `json:"create_archive"`
	CreateEbook   bool     `json:"create_ebook"`
}

type deleteBookmarksPayload struct {
	Ids []int `json:"ids" validate:"required"`
}

type getBookmarksResponse struct {
	Bookmarks []model.BookmarkDTO `json:"bookmarks"`
	MaxPage   int                 `json:"maxPage"`
	Page      int                 `json:"page"`
}

// HandleGetBookmarks returns a list of bookmarks with pagination and filtering
//
//	@Summary					Get bookmarks list
//	@Tags						bookmarks
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						page		query	int		false	"Page number (default: 1)"
//	@Param						keyword		query	string	false	"Search keyword"
//	@Param						tags		query	string	false	"Comma-separated list of tags"
//	@Param						exclude		query	string	false	"Comma-separated list of excluded tags"
//	@Produce					json
//	@Success					200	{object}	getBookmarksResponse
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Router						/api/v1/bookmarks [get]
func HandleGetBookmarks(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	// Get URL queries
	keyword := c.Request().URL.Query().Get("keyword")
	strPage := c.Request().URL.Query().Get("page")
	strTags := c.Request().URL.Query().Get("tags")
	strExcludedTags := c.Request().URL.Query().Get("exclude")

	// Parse tags
	var tags []string
	if strTags != "" {
		tags = strings.Split(strTags, ",")
	}

	var excludedTags []string
	if strExcludedTags != "" {
		excludedTags = strings.Split(strExcludedTags, ",")
	}

	// Parse page
	page, _ := strconv.Atoi(strPage)
	if page < 1 {
		page = 1
	}

	// Prepare filter for database
	searchOptions := model.DBGetBookmarksOptions{
		Tags:         tags,
		ExcludedTags: excludedTags,
		Keyword:      keyword,
		Limit:        30,
		Offset:       (page - 1) * 30,
		OrderMethod:  model.ByLastAdded,
	}

	// Calculate max page
	nBookmarks, err := deps.Database().GetBookmarksCount(c.Request().Context(), searchOptions)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to get bookmarks count")
		return
	}
	maxPage := int(math.Ceil(float64(nBookmarks) / 30))

	// Fetch bookmarks
	bookmarks, err := deps.Database().GetBookmarks(c.Request().Context(), searchOptions)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to get bookmarks")
		return
	}

	// Set additional fields for each bookmark
	for i := range bookmarks {
		bookmarks[i].HasEbook = deps.Domains().Bookmarks().HasEbook(&bookmarks[i])
		bookmarks[i].HasArchive = deps.Domains().Bookmarks().HasArchive(&bookmarks[i])
		bookmarks[i].ImageURL = fmt.Sprintf("/bookmark/%d/thumb", bookmarks[i].ID)
	}

	response.SendJSON(c, http.StatusOK, getBookmarksResponse{
		Bookmarks: bookmarks,
		MaxPage:   maxPage,
		Page:      page,
	})
}

// HandleGetBookmark returns a single bookmark by ID
//
//	@Summary					Get bookmark by ID
//	@Tags						bookmarks
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						id		path	int	true	"Bookmark ID"
//	@Produce					json
//	@Success					200	{object}	model.BookmarkDTO
//	@Failure					400	{object}	nil	"Invalid bookmark ID"
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					404	{object}	nil	"Bookmark not found"
//	@Router						/api/v1/bookmarks/{id} [get]
func HandleGetBookmark(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	bookmark, err := deps.Domains().Bookmarks().GetBookmark(c.Request().Context(), model.DBID(bookmarkID))
	if err != nil {
		if errors.Is(err, model.ErrBookmarkNotFound) {
			response.SendError(c, http.StatusNotFound, "Bookmark not found")
		} else {
			response.SendError(c, http.StatusInternalServerError, "Failed to get bookmark")
		}
		return
	}

	// Set image URL
	bookmark.ImageURL = fmt.Sprintf("/bookmark/%d/thumb", bookmark.ID)

	response.SendJSON(c, http.StatusOK, bookmark)
}

// HandleCreateBookmark creates a new bookmark
//
//	@Summary					Create a new bookmark
//	@Tags						bookmarks
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						payload	body	createBookmarkPayload	true	"Create Bookmark Payload"
//	@Produce					json
//	@Success					201	{object}	model.BookmarkDTO
//	@Failure					400	{object}	nil	"Invalid request payload"
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					500	{object}	nil	"Internal server error"
//	@Router						/api/v1/bookmarks [post]
func HandleCreateBookmark(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	// Parse request payload
	var payload createBookmarkPayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Create bookmark DTO
	bookmark := model.BookmarkDTO{
		URL:           payload.URL,
		Title:         payload.Title,
		Excerpt:       payload.Excerpt,
		Author:        payload.Author,
		Public:        payload.Public,
		CreateArchive: payload.CreateArchive,
		CreateEbook:   payload.CreateEbook,
	}

	// Convert tag names to TagDTO
	for _, tagName := range payload.Tags {
		bookmark.Tags = append(bookmark.Tags, model.TagDTO{
			Tag: model.Tag{Name: tagName},
		})
	}

	// Save bookmark to database
	savedBookmarks, err := deps.Database().SaveBookmarks(c.Request().Context(), true, bookmark)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to create bookmark")
		return
	}

	if len(savedBookmarks) == 0 {
		response.SendError(c, http.StatusInternalServerError, "Failed to create bookmark")
		return
	}

	savedBookmark := savedBookmarks[0]

	// Set additional fields
	savedBookmark.HasEbook = deps.Domains().Bookmarks().HasEbook(&savedBookmark)
	savedBookmark.HasArchive = deps.Domains().Bookmarks().HasArchive(&savedBookmark)
	savedBookmark.ImageURL = fmt.Sprintf("/bookmark/%d/thumb", savedBookmark.ID)

	response.SendJSON(c, http.StatusCreated, savedBookmark)
}

// HandleUpdateBookmark updates an existing bookmark
//
//	@Summary					Update a bookmark
//	@Tags						bookmarks
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						id		path	int	true	"Bookmark ID"
//	@Param						payload	body	updateBookmarkPayload	true	"Update Bookmark Payload"
//	@Produce					json
//	@Success					200	{object}	model.BookmarkDTO
//	@Failure					400	{object}	nil	"Invalid request payload or bookmark ID"
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					404	{object}	nil	"Bookmark not found"
//	@Failure					500	{object}	nil	"Internal server error"
//	@Router						/api/v1/bookmarks/{id} [put]
func HandleUpdateBookmark(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	// Check if bookmark exists
	existingBookmark, err := deps.Domains().Bookmarks().GetBookmark(c.Request().Context(), model.DBID(bookmarkID))
	if err != nil {
		if errors.Is(err, model.ErrBookmarkNotFound) {
			response.SendError(c, http.StatusNotFound, "Bookmark not found")
		} else {
			response.SendError(c, http.StatusInternalServerError, "Failed to get bookmark")
		}
		return
	}

	// Parse request payload
	var payload updateBookmarkPayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Update bookmark fields
	existingBookmark.URL = payload.URL
	existingBookmark.Title = payload.Title
	existingBookmark.Excerpt = payload.Excerpt
	existingBookmark.Author = payload.Author
	existingBookmark.Public = payload.Public
	existingBookmark.CreateArchive = payload.CreateArchive
	existingBookmark.CreateEbook = payload.CreateEbook

	// Convert tag names to TagDTO
	existingBookmark.Tags = []model.TagDTO{}
	for _, tagName := range payload.Tags {
		existingBookmark.Tags = append(existingBookmark.Tags, model.TagDTO{
			Tag: model.Tag{Name: tagName},
		})
	}

	// Save updated bookmark to database
	updatedBookmarks, err := deps.Database().SaveBookmarks(c.Request().Context(), false, *existingBookmark)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to update bookmark")
		return
	}

	if len(updatedBookmarks) == 0 {
		response.SendError(c, http.StatusInternalServerError, "Failed to update bookmark")
		return
	}

	updatedBookmark := updatedBookmarks[0]

	// Set additional fields
	updatedBookmark.HasEbook = deps.Domains().Bookmarks().HasEbook(&updatedBookmark)
	updatedBookmark.HasArchive = deps.Domains().Bookmarks().HasArchive(&updatedBookmark)
	updatedBookmark.ImageURL = fmt.Sprintf("/bookmark/%d/thumb", updatedBookmark.ID)

	response.SendJSON(c, http.StatusOK, updatedBookmark)
}

// HandleDeleteBookmark deletes a single bookmark by ID
//
//	@Summary					Delete a bookmark
//	@Tags						bookmarks
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						id		path	int	true	"Bookmark ID"
//	@Produce					json
//	@Success					204	{object}	nil	"No content"
//	@Failure					400	{object}	nil	"Invalid bookmark ID"
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					404	{object}	nil	"Bookmark not found"
//	@Failure					500	{object}	nil	"Internal server error"
//	@Router						/api/v1/bookmarks/{id} [delete]
func HandleDeleteBookmark(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	bookmarkID, err := strconv.Atoi(c.Request().PathValue("id"))
	if err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid bookmark ID")
		return
	}

	// Check if bookmark exists
	exists, err := deps.Domains().Bookmarks().BookmarkExists(c.Request().Context(), bookmarkID)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to check bookmark existence")
		return
	}

	if !exists {
		response.SendError(c, http.StatusNotFound, "Bookmark not found")
		return
	}

	// Delete bookmark
	err = deps.Database().DeleteBookmarks(c.Request().Context(), bookmarkID)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to delete bookmark")
		return
	}

	c.ResponseWriter().WriteHeader(http.StatusNoContent)
}

// HandleDeleteBookmarks deletes multiple bookmarks by IDs
//
//	@Summary					Delete multiple bookmarks
//	@Tags						bookmarks
//	@securityDefinitions.apikey	ApiKeyAuth
//	@Param						payload	body	deleteBookmarksPayload	true	"Delete Bookmarks Payload"
//	@Produce					json
//	@Success					204	{object}	nil	"No content"
//	@Failure					400	{object}	nil	"Invalid request payload"
//	@Failure					403	{object}	nil	"Token not provided/invalid"
//	@Failure					500	{object}	nil	"Internal server error"
//	@Router						/api/v1/bookmarks [delete]
func HandleDeleteBookmarks(deps model.Dependencies, c model.WebContext) {
	if err := middleware.RequireLoggedInUser(deps, c); err != nil {
		response.SendError(c, http.StatusForbidden, err.Error())
		return
	}

	// Parse request payload
	var payload deleteBookmarksPayload
	if err := json.NewDecoder(c.Request().Body).Decode(&payload); err != nil {
		response.SendError(c, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if len(payload.Ids) == 0 {
		response.SendError(c, http.StatusBadRequest, "No bookmark IDs provided")
		return
	}

	// Delete bookmarks
	err := deps.Database().DeleteBookmarks(c.Request().Context(), payload.Ids...)
	if err != nil {
		response.SendError(c, http.StatusInternalServerError, "Failed to delete bookmarks")
		return
	}

	c.ResponseWriter().WriteHeader(http.StatusNoContent)
}
