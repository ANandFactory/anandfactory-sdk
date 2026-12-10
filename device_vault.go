package anandfactory

import (
	"context"
	"fmt"
	"net/url"
)

// DeviceVaultDevices lists all devices in the device vault.
func (c *Client) DeviceVaultDevices(ctx context.Context) ([]MediaDevice, error) {
	data, err := c.get(ctx, "/services/device-vault/devices")
	if err != nil {
		return nil, err
	}
	type resp struct {
		Devices []MediaDevice `json:"devices"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Devices, nil
}

// DeviceVaultEntries lists entries for a device via the device vault API.
func (c *Client) DeviceVaultEntries(ctx context.Context, rootID string, afterLSN uint64, limit int, lanes string) ([]MediaEntry, error) {
	path := fmt.Sprintf("/services/device-vault/entries?root_id=%s", url.QueryEscape(rootID))
	if afterLSN > 0 {
		path += fmt.Sprintf("&after_lsn=%d", afterLSN)
	}
	if limit > 0 {
		path += fmt.Sprintf("&limit=%d", limit)
	}
	if lanes != "" {
		path += "&lanes=" + url.QueryEscape(lanes)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	type resp struct {
		Entries []MediaEntry `json:"entries"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Entries, nil
}

// DeviceVaultSegments lists segments for a device via the device vault API.
func (c *Client) DeviceVaultSegments(ctx context.Context, rootID string) ([]MediaSegment, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/device-vault/segments?root_id=%s", url.QueryEscape(rootID)))
	if err != nil {
		return nil, err
	}
	type resp struct {
		Segments []MediaSegment `json:"segments"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Segments, nil
}

// DeviceVaultStatus returns device status via the device vault API.
func (c *Client) DeviceVaultStatus(ctx context.Context, rootID string) (*MediaStatus, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/device-vault/status?root_id=%s", url.QueryEscape(rootID)))
	if err != nil {
		return nil, err
	}
	return decode[MediaStatus](data)
}

// DeviceVaultHookList lists all hooks via the device vault API.
func (c *Client) DeviceVaultHookList(ctx context.Context) ([]MediaHook, error) {
	data, err := c.get(ctx, "/services/device-vault/hooks")
	if err != nil {
		return nil, err
	}
	type resp struct {
		Hooks []MediaHook `json:"hooks"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Hooks, nil
}

// DeviceVaultHookGet returns a hook by name.
func (c *Client) DeviceVaultHookGet(ctx context.Context, name string) (*MediaHook, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/device-vault/hooks/%s", url.PathEscape(name)))
	if err != nil {
		return nil, err
	}
	return decode[MediaHook](data)
}

// DeviceVaultHookDelete deletes a hook by name.
func (c *Client) DeviceVaultHookDelete(ctx context.Context, name string) error {
	return c.del(ctx, fmt.Sprintf("/services/device-vault/hooks/%s", url.PathEscape(name)))
}

// DeviceVaultShareList lists shares for a device.
func (c *Client) DeviceVaultShareList(ctx context.Context, rootID string) ([]MediaShare, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/device-vault/shares?root_id=%s", url.QueryEscape(rootID)))
	if err != nil {
		return nil, err
	}
	type resp struct {
		Shares []MediaShare `json:"shares"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Shares, nil
}
