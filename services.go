package anandfactory

import (
	"context"
	"fmt"
)

func (c *Client) Calibrate(ctx context.Context, providerID, programID, imagePath string, opts *CalibrateOptions) (*CalibrationResult, error) {
	extra := map[string]string{
		"provider_id": providerID,
		"program_id":  programID,
	}
	if opts != nil && opts.StationID != "" {
		extra["station_id"] = opts.StationID
	}
	data, err := c.uploadFile(ctx, "/services/calibrate", "file", imagePath, extra)
	if err != nil {
		return nil, err
	}
	return decode[CalibrationResult](data)
}

type CalibrateOptions struct {
	StationID string
}

type CreateSessionRequest struct {
	Service      string `json:"service"`
	DeviceSerial string `json:"device_serial,omitempty"`
	ProgramID    string `json:"program_id,omitempty"`
	StationID    string `json:"station_id,omitempty"`
}

func (c *Client) CreateServiceSession(ctx context.Context, req CreateSessionRequest) (*ServiceSession, error) {
	body := map[string]any{"service": req.Service}
	if req.DeviceSerial != "" {
		body["device_serial"] = req.DeviceSerial
	}
	if req.ProgramID != "" {
		body["program_id"] = req.ProgramID
	}
	if req.StationID != "" {
		body["station_id"] = req.StationID
	}
	data, err := c.post(ctx, "/services/sessions", body)
	if err != nil {
		return nil, err
	}
	return decode[ServiceSession](data)
}

func (c *Client) CreateLimitBundle(ctx context.Context, req map[string]any) (*ServiceLimitBundle, error) {
	data, err := c.post(ctx, "/services/bundles", req)
	if err != nil {
		return nil, err
	}
	return decode[ServiceLimitBundle](data)
}

func (c *Client) ListLimitBundles(ctx context.Context) ([]ServiceLimitBundle, error) {
	data, err := c.get(ctx, "/services/bundles")
	if err != nil {
		return nil, err
	}
	return decodeList[ServiceLimitBundle](data)
}

func (c *Client) GetLimitBundle(ctx context.Context, id string) (*ServiceLimitBundle, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/bundles/%s", id))
	if err != nil {
		return nil, err
	}
	return decode[ServiceLimitBundle](data)
}

func (c *Client) UpdateLimitBundle(ctx context.Context, id string, updates map[string]any) (*ServiceLimitBundle, error) {
	data, err := c.patch(ctx, fmt.Sprintf("/services/bundles/%s", id), updates)
	if err != nil {
		return nil, err
	}
	return decode[ServiceLimitBundle](data)
}

func (c *Client) DeleteLimitBundle(ctx context.Context, id string) error {
	return c.del(ctx, fmt.Sprintf("/services/bundles/%s", id))
}

func (c *Client) AddLimitRule(ctx context.Context, bundleID string, req map[string]any) (*ServiceLimitRule, error) {
	data, err := c.post(ctx, fmt.Sprintf("/services/bundles/%s/rules", bundleID), req)
	if err != nil {
		return nil, err
	}
	return decode[ServiceLimitRule](data)
}

func (c *Client) RemoveLimitRule(ctx context.Context, bundleID, ruleID string) error {
	return c.del(ctx, fmt.Sprintf("/services/bundles/%s/rules/%s", bundleID, ruleID))
}

func (c *Client) AssignDeviceBundle(ctx context.Context, deviceID, bundleID string) error {
	_, err := c.post(ctx, fmt.Sprintf("/services/devices/%s/bundle", deviceID), map[string]any{
		"bundle_id": bundleID,
	})
	return err
}

func (c *Client) GetDeviceBundle(ctx context.Context, deviceID string) (*ServiceLimitBundle, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/devices/%s/bundle", deviceID))
	if err != nil {
		return nil, err
	}
	return decode[ServiceLimitBundle](data)
}

func (c *Client) RemoveDeviceBundle(ctx context.Context, deviceID string) error {
	return c.del(ctx, fmt.Sprintf("/services/devices/%s/bundle", deviceID))
}

func (c *Client) GetDeviceUsage(ctx context.Context, deviceID string) (*DeviceUsage, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/devices/%s/usage", deviceID))
	if err != nil {
		return nil, err
	}
	return decode[DeviceUsage](data)
}

func IsLimitExceeded(err error) bool {
	if e, ok := err.(*APIError); ok {
		return e.Message == "limit_exceeded"
	}
	return false
}

