package anandfactory

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Task represents a server-side async task. Heavy operations (builds, report
// generation) run as tasks. The server either completes them synchronously
// (200 + result) or returns 202 + task_id when the operation exceeds the
// server-side timeout. The SDK handles both cases transparently.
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

// TaskError is returned when a task completes with status "failed".
type TaskError struct {
	TaskID  int64
	Message string
}

func (e *TaskError) Error() string {
	return fmt.Sprintf("task %d failed: %s", e.TaskID, e.Message)
}

// asyncResponse is the shape of a 202 Accepted response from the server.
type asyncResponse struct {
	Status  string `json:"status"`
	TaskID  int64  `json:"task_id"`
	PollURL string `json:"poll_url"`
}

// GetTask returns a task by ID.
func (c *Client) GetTask(ctx context.Context, id int64) (*Task, error) {
	data, err := c.get(ctx, fmt.Sprintf("/tasks/%d", id))
	if err != nil {
		return nil, err
	}
	return decode[Task](data)
}

// WaitForTask polls a task until it reaches a terminal state or the context
// is cancelled. Returns the completed task or an error.
func (c *Client) WaitForTask(ctx context.Context, taskID int64) (*Task, error) {
	poll := 500 * time.Millisecond
	for {
		task, err := c.GetTask(ctx, taskID)
		if err != nil {
			return nil, err
		}
		switch task.Status {
		case "completed":
			return task, nil
		case "failed":
			return task, &TaskError{TaskID: task.ID, Message: task.LastError}
		}
		select {
		case <-ctx.Done():
			return task, ctx.Err()
		case <-time.After(poll):
		}
	}
}

// doTaskAware makes a request that may return 200 (sync result) or 202
// (async task). If 202, it auto-polls the task until completion and returns
// the task's Result field as the response body. Callers never see task IDs.
func (c *Client) doTaskAware(ctx context.Context, method, path string, body any) ([]byte, error) {
	var data []byte
	var err error

	if body != nil {
		data, err = c.post(ctx, path, body)
	} else {
		data, err = c.do(ctx, method, path, nil, "")
	}
	if err != nil {
		return nil, err
	}

	// Check if the response is an async 202-style response
	var ar asyncResponse
	if json.Unmarshal(data, &ar) == nil && ar.Status == "pending" && ar.TaskID > 0 {
		task, err := c.WaitForTask(ctx, ar.TaskID)
		if err != nil {
			return nil, err
		}
		if task.Result != nil {
			return task.Result, nil
		}
		return data, nil
	}

	return data, nil
}
