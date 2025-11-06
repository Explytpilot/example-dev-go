package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/go-shiori/shiori/internal/model"
)

// InternalClient provides HTTP client for internal endpoint communication
type InternalClient struct {
	baseURL string
	client  *http.Client
}

func NewInternalClient(baseURL string) *InternalClient {
	return &InternalClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 10 * time.Second, // Short timeout for internal calls
		},
	}
}

// Storage methods
func (c *InternalClient) StorageFileExists(ctx context.Context, path string) (bool, error) {
	u := fmt.Sprintf("%s/internal/storage/exists?path=%s", c.baseURL, url.QueryEscape(path))
	
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return false, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var response struct {
		Exists bool `json:"exists"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return false, fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Exists, nil
}

func (c *InternalClient) StorageWriteData(ctx context.Context, path string, data []byte) error {
	payload := map[string]interface{}{
		"path": path,
		"data": data,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	u := fmt.Sprintf("%s/internal/storage/write", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(jsonData))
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

// Auth methods
func (c *InternalClient) AuthValidateToken(ctx context.Context, token string) (*model.AccountDTO, error) {
	payload := map[string]string{"token": token}
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	u := fmt.Sprintf("%s/internal/auth/validate", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(jsonData))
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
		return nil, fmt.Errorf("token validation failed with status: %d", resp.StatusCode)
	}

	var account model.AccountDTO
	if err := json.NewDecoder(resp.Body).Decode(&account); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &account, nil
}

// Tags methods
func (c *InternalClient) TagsList(ctx context.Context, opts model.ListTagsOptions) ([]model.TagDTO, error) {
	u := fmt.Sprintf("%s/internal/tags", c.baseURL)
	// TODO: Add query parameters based on opts
	
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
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

	var tags []model.TagDTO
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return tags, nil
}

func (c *InternalClient) TagsGet(ctx context.Context, id int) (model.TagDTO, error) {
	u := fmt.Sprintf("%s/internal/tags/%d", c.baseURL, id)
	
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.TagDTO{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var tag model.TagDTO
	if err := json.NewDecoder(resp.Body).Decode(&tag); err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return tag, nil
}

func (c *InternalClient) TagsCreate(ctx context.Context, tag model.TagDTO) (model.TagDTO, error) {
	jsonData, err := json.Marshal(tag)
	if err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to marshal payload: %w", err)
	}

	u := fmt.Sprintf("%s/internal/tags", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(jsonData))
	if err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return model.TagDTO{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var createdTag model.TagDTO
	if err := json.NewDecoder(resp.Body).Decode(&createdTag); err != nil {
		return model.TagDTO{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return createdTag, nil
}

// Database methods
func (c *InternalClient) DBGetBookmark(ctx context.Context, id int) (model.BookmarkDTO, bool, error) {
	u := fmt.Sprintf("%s/internal/db/bookmarks/%d", c.baseURL, id)
	
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return model.BookmarkDTO{}, false, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return model.BookmarkDTO{}, false, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return model.BookmarkDTO{}, false, nil
	}

	if resp.StatusCode != http.StatusOK {
		return model.BookmarkDTO{}, false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var bookmark model.BookmarkDTO
	if err := json.NewDecoder(resp.Body).Decode(&bookmark); err != nil {
		return model.BookmarkDTO{}, false, fmt.Errorf("failed to decode response: %w", err)
	}

	return bookmark, true, nil
}

func (c *InternalClient) DBSaveBookmarks(ctx context.Context, update bool, bookmarks ...model.BookmarkDTO) ([]model.BookmarkDTO, error) {
	payload := map[string]interface{}{
		"bookmarks": bookmarks,
		"update":    update,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	u := fmt.Sprintf("%s/internal/db/bookmarks", c.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", u, bytes.NewReader(jsonData))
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