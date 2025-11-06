package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-shiori/shiori/internal/model"
)

type BookmarksClient struct {
	baseURL string
	client  *http.Client
}

func NewBookmarksClient(baseURL string) *BookmarksClient {
	return &BookmarksClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *BookmarksClient) GetBookmark(ctx context.Context, id int) (*model.BookmarkDTO, error) {
	url := fmt.Sprintf("%s/bookmarks/%d", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var bookmark model.BookmarkDTO
	if err := json.NewDecoder(resp.Body).Decode(&bookmark); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &bookmark, nil
}

func (c *BookmarksClient) UpdateBookmarkCache(ctx context.Context, bookmark model.BookmarkDTO, keepMetadata, skipExist bool) (*model.BookmarkDTO, error) {
	payload := map[string]interface{}{
		"bookmark":      bookmark,
		"keep_metadata": keepMetadata,
		"skip_exist":    skipExist,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/bookmarks/%d/cache", c.baseURL, bookmark.ID)
	req, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var updatedBookmark model.BookmarkDTO
	if err := json.NewDecoder(resp.Body).Decode(&updatedBookmark); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &updatedBookmark, nil
}

func (c *BookmarksClient) BookmarkExists(ctx context.Context, id int) (bool, error) {
	url := fmt.Sprintf("%s/bookmarks/%d/exists", c.baseURL, id)

	req, err := http.NewRequestWithContext(ctx, "HEAD", url, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}

func (c *BookmarksClient) GetBookmarks(ctx context.Context, opts model.DBGetBookmarksOptions) ([]model.BookmarkDTO, error) {
	// For now, return empty slice - external service would implement full search
	// In real implementation, this would convert opts to query parameters
	return []model.BookmarkDTO{}, nil
}

func (c *BookmarksClient) SaveBookmarks(ctx context.Context, create bool, bookmarks ...model.BookmarkDTO) ([]model.BookmarkDTO, error) {
	log.Printf("[BOOKMARKS CLIENT] Sending SaveBookmarks request to %s/bookmarks", c.baseURL)
	payload := map[string]interface{}{
		"create":    create,
		"bookmarks": bookmarks,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/bookmarks", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var savedBookmarks []model.BookmarkDTO
	if err := json.NewDecoder(resp.Body).Decode(&savedBookmarks); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return savedBookmarks, nil
}

func (c *BookmarksClient) DeleteBookmarks(ctx context.Context, ids ...int) error {
	payload := map[string]interface{}{
		"ids": ids,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	url := fmt.Sprintf("%s/bookmarks", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "DELETE", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
