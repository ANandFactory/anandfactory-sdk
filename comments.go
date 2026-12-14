package anandfactory

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type Comment struct {
	ID              string              `json:"id"`
	EntityType      string              `json:"entity_type"`
	EntityID        string              `json:"entity_id"`
	OrgID           string              `json:"org_id"`
	AuthorName      string              `json:"author_name"`
	AuthorTokenType string              `json:"author_token_type"`
	DeviceID        string              `json:"device_id,omitempty"`
	Body            string              `json:"body"`
	Attachments     []CommentAttachment `json:"attachments"`
	ParentID        string              `json:"parent_id,omitempty"`
	Status          string              `json:"status,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

type CommentAttachment struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
	Type string `json:"type,omitempty"`
	Size int64  `json:"size,omitempty"`
}

type CreateCommentParams struct {
	EntityType  string              `json:"entity_type"`
	EntityID    string              `json:"entity_id"`
	Body        string              `json:"body"`
	ParentID    string              `json:"parent_id,omitempty"`
	Attachments []CommentAttachment `json:"attachments,omitempty"`
}

type CommentListResult struct {
	Comments []Comment `json:"comments"`
	Total    int64     `json:"total"`
}

func (c *Client) CreateComment(ctx context.Context, params CreateCommentParams) (*Comment, error) {
	data, err := c.post(ctx, "/comments", params)
	if err != nil {
		return nil, err
	}
	return decode[Comment](data)
}

func (c *Client) ListComments(ctx context.Context, entityType, entityID string, opts *ListOptions) (*CommentListResult, error) {
	path := "/comments?entity_type=" + entityType + "&entity_id=" + entityID
	data, err := c.get(ctx, appendListQuery(path, opts))
	if err != nil {
		return nil, err
	}
	var result CommentListResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteComment(ctx context.Context, id string) error {
	return c.del(ctx, "/comments/"+id)
}

// --- Cases (threaded support cases = root comments with status) ---

type CreateCaseParams struct {
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Body       string `json:"body"`
}

type CaseListResult struct {
	Cases []Comment `json:"cases"`
	Total int64     `json:"total"`
}

type CaseDetailResult struct {
	Case    Comment   `json:"case"`
	Replies []Comment `json:"replies"`
}

func (c *Client) CreateCase(ctx context.Context, params CreateCaseParams) (*Comment, error) {
	data, err := c.post(ctx, "/cases", params)
	if err != nil {
		return nil, err
	}
	return decode[Comment](data)
}

func (c *Client) ListCases(ctx context.Context, entityType, entityID, status string, opts *ListOptions) (*CaseListResult, error) {
	path := "/cases?entity_type=" + entityType + "&entity_id=" + entityID
	if status != "" {
		path += "&status=" + status
	}
	data, err := c.get(ctx, appendListQuery(path, opts))
	if err != nil {
		return nil, err
	}
	var result CaseListResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetCase(ctx context.Context, id string, opts *ListOptions) (*CaseDetailResult, error) {
	data, err := c.get(ctx, appendListQuery("/cases/"+id, opts))
	if err != nil {
		return nil, err
	}
	var result CaseDetailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ReplyCaseComment(ctx context.Context, caseID, body string) (*Comment, error) {
	data, err := c.post(ctx, "/cases/"+caseID+"/reply", map[string]string{"body": body})
	if err != nil {
		return nil, err
	}
	return decode[Comment](data)
}

func (c *Client) ReplyCaseWithFiles(ctx context.Context, caseID, body string, filePaths []string) (*Comment, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	w.WriteField("body", body)
	for _, fp := range filePaths {
		file, err := os.Open(fp)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", fp, err)
		}
		part, err := w.CreateFormFile("files", filepath.Base(fp))
		if err != nil {
			file.Close()
			return nil, err
		}
		io.Copy(part, file)
		file.Close()
	}
	w.Close()
	data, err := c.postMultipart(ctx, "/cases/"+caseID+"/reply", w.FormDataContentType(), &buf)
	if err != nil {
		return nil, err
	}
	return decode[Comment](data)
}

func (c *Client) UpdateCaseStatus(ctx context.Context, caseID, status string) error {
	_, err := c.patch(ctx, "/cases/"+caseID+"/status", map[string]string{"status": status})
	return err
}

type ImportEmailResult struct {
	CaseID           string `json:"case_id"`
	Subject          string `json:"subject"`
	MessagesImported int    `json:"messages_imported"`
}

func (c *Client) ImportEmailCase(ctx context.Context, threadJSONPath string, filePaths []string) (*ImportEmailResult, error) {
	threadData, err := os.ReadFile(threadJSONPath)
	if err != nil {
		return nil, fmt.Errorf("read thread file: %w", err)
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	threadField, _ := w.CreateFormField("thread")
	threadField.Write(threadData)
	for _, fp := range filePaths {
		file, err := os.Open(fp)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", fp, err)
		}
		part, err := w.CreateFormFile(filepath.Base(fp), filepath.Base(fp))
		if err != nil {
			file.Close()
			return nil, err
		}
		io.Copy(part, file)
		file.Close()
	}
	w.Close()
	data, err := c.postMultipart(ctx, "/cases/import-email", w.FormDataContentType(), &buf)
	if err != nil {
		return nil, err
	}
	return decode[ImportEmailResult](data)
}

type DeviceEvent struct {
	ID         int64                  `json:"id"`
	DeviceID   string                 `json:"device_id"`
	EventType  string                 `json:"event_type"`
	ActorOrgID string                 `json:"actor_org_id"`
	ActorName  string                 `json:"actor_name"`
	Summary    string                 `json:"summary"`
	Metadata   map[string]interface{} `json:"metadata"`
	CreatedAt  time.Time              `json:"created_at"`
}

type DeviceEventListResult struct {
	Events []DeviceEvent `json:"events"`
	Total  int64         `json:"total"`
}

func (c *Client) ListDeviceEvents(ctx context.Context, deviceID string, opts *ListOptions) (*DeviceEventListResult, error) {
	path := "/devices/" + deviceID + "/events"
	data, err := c.get(ctx, appendListQuery(path, opts))
	if err != nil {
		return nil, err
	}
	var result DeviceEventListResult
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
