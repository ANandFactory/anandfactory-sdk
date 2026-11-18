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

func (c *Client) CreateServiceKey(ctx context.Context, req map[string]any) (*ServiceKeyCreateResponse, error) {
	data, err := c.post(ctx, "/services/keys", req)
	if err != nil {
		return nil, err
	}
	return decode[ServiceKeyCreateResponse](data)
}

func (c *Client) ListServiceKeys(ctx context.Context, programID string) ([]ServiceKey, error) {
	path := "/services/keys"
	if programID != "" {
		path += fmt.Sprintf("?program_id=%s", programID)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decodeList[ServiceKey](data)
}

func (c *Client) GetServiceKey(ctx context.Context, id string) (*ServiceKey, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/keys/%s", id))
	if err != nil {
		return nil, err
	}
	return decode[ServiceKey](data)
}

func (c *Client) RevokeServiceKey(ctx context.Context, id string) error {
	return c.del(ctx, fmt.Sprintf("/services/keys/%s", id))
}

func (c *Client) RotateServiceKey(ctx context.Context, id string, gracePeriodHours int) (*ServiceKeyCreateResponse, error) {
	data, err := c.post(ctx, fmt.Sprintf("/services/keys/%s/rotate", id), map[string]any{
		"grace_period_hours": gracePeriodHours,
	})
	if err != nil {
		return nil, err
	}
	return decode[ServiceKeyCreateResponse](data)
}

func (c *Client) CreateServiceSession(ctx context.Context, key, deviceSerial, service string) (*ServiceSession, error) {
	data, err := c.post(ctx, "/services/sessions", map[string]any{
		"key":           key,
		"device_serial": deviceSerial,
		"service":       service,
	})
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

func (c *Client) ListLimitBundles(ctx context.Context, programID string) ([]ServiceLimitBundle, error) {
	path := "/services/bundles"
	if programID != "" {
		path += fmt.Sprintf("?program_id=%s", programID)
	}
	data, err := c.get(ctx, path)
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

func (c *Client) RemoveLimitRule(ctx context.Context, bundleID, service string) error {
	return c.del(ctx, fmt.Sprintf("/services/bundles/%s/rules/%s", bundleID, service))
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

