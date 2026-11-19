package anandfactory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type Task struct {
	ID         int64            `json:"id"`
	TaskType   string           `json:"task_type"`
	Status     string           `json:"status"`
	Payload    json.RawMessage  `json:"payload,omitempty"`
	Result     json.RawMessage  `json:"result,omitempty"`
	OrgID      string           `json:"org_id"`
	DeviceID   string           `json:"device_id"`
	InstanceID string           `json:"instance_id"`
	Attempts   int              `json:"attempts"`
	LastError  string           `json:"last_error"`
	CreatedAt  time.Time        `json:"created_at"`
	PickedAt   *time.Time       `json:"picked_at,omitempty"`
	FinishedAt *time.Time       `json:"finished_at,omitempty"`
}

func (c *Client) GetTask(ctx context.Context, id int64) (*Task, error) {
	data, err := c.get(ctx, fmt.Sprintf("/tasks/%d", id))
	if err != nil {
		return nil, err
	}
	return decode[Task](data)
}
