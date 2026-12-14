package anandfactory

import (
	"context"
	"encoding/json"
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
