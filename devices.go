package anandfactory

import (
	"context"
	"encoding/json"
	"net/url"
)

func (c *Client) ListDevices(ctx context.Context, productID string, opts *ListOptions) ([]Device, error) {
	path := "/devices"
	if productID != "" {
		path += "?product=" + productID
	}
	data, err := c.get(ctx, appendListQuery(path, opts))
	if err != nil {
		return nil, err
	}
	return decodeList[Device](data)
}

func (c *Client) GetDevice(ctx context.Context, id string) (*Device, error) {
	data, err := c.get(ctx, "/devices/"+id)
	if err != nil {
		return nil, err
	}
	return decode[Device](data)
}

// LookupDevice finds a device by persistent ID + product, serial, or activation code.
// Exactly one of the lookup params should be set.
func (c *Client) LookupDevice(ctx context.Context, opts DeviceLookupParams) (*Device, error) {
	q := url.Values{}
	if opts.PersistentID != "" {
		q.Set("persistent_id", opts.PersistentID)
	}
	if opts.ProductID != "" {
		q.Set("product_id", opts.ProductID)
	}
	if opts.Serial != "" {
		q.Set("serial", opts.Serial)
	}
	if opts.ActivationCode != "" {
		q.Set("activation_code", opts.ActivationCode)
	}
	data, err := c.get(ctx, "/devices/lookup?"+q.Encode())
	if err != nil {
		return nil, err
	}
	return decode[Device](data)
}

type DeviceLookupParams struct {
	PersistentID   string
	ProductID      string
	Serial         string
	ActivationCode string
}

func (c *Client) UpdateDeviceStatus(ctx context.Context, id, status string) (*Device, error) {
	data, err := c.patch(ctx, "/devices/"+id, map[string]string{"status": status})
	if err != nil {
		return nil, err
	}
	return decode[Device](data)
}

// DeviceActivation is returned by ActivateDevice.
type DeviceActivation struct {
	DeviceToken string `json:"device_token"`
	RecoveryKey string `json:"recovery_key"`
	Device      Device `json:"device"`
}

// ActivateDevice activates a consumer device and returns a device token + recovery key.
// For connect-mode products, activationCode can be empty.
func (c *Client) ActivateDevice(ctx context.Context, serial, activationCode string) (*DeviceActivation, error) {
	req := map[string]string{"serial": serial}
	if activationCode != "" {
		req["activation_code"] = activationCode
	}
	data, err := c.post(ctx, "/devices/activate", req)
	if err != nil {
		return nil, err
	}
	return decode[DeviceActivation](data)
}

// DeviceRecovery is returned by RecoverDevice.
type DeviceRecovery struct {
	DeviceToken string `json:"device_token"`
	Device      Device `json:"device"`
}

// RecoverDevice mints a new device token using the recovery key (invalidates the old token).
func (c *Client) RecoverDevice(ctx context.Context, serial, recoveryKey string) (*DeviceRecovery, error) {
	data, err := c.post(ctx, "/devices/recover", map[string]string{
		"serial":       serial,
		"recovery_key": recoveryKey,
	})
	if err != nil {
		return nil, err
	}
	return decode[DeviceRecovery](data)
}

// ResetDevice clears activation so the device can be re-activated (org admin only).
func (c *Client) ResetDevice(ctx context.Context, deviceID string) (*json.RawMessage, error) {
	data, err := c.post(ctx, "/devices/"+deviceID+"/reset", nil)
	if err != nil {
		return nil, err
	}
	raw := json.RawMessage(data)
	return &raw, nil
}

// DeviceSessionResult is returned by CreateDeviceSession.
type DeviceSessionResult struct {
	SessionToken string `json:"session_token"`
	Service      string `json:"service"`
	Endpoint     string `json:"endpoint"`
	ExpiresAt    string `json:"expires_at"`
}

// CreateDeviceSession creates a service session using a device token.
// Requires the client to be configured with an anf_dev_ token.
func (c *Client) CreateDeviceSession(ctx context.Context, service string) (*DeviceSessionResult, error) {
	data, err := c.post(ctx, "/devices/sessions", map[string]string{"service": service})
	if err != nil {
		return nil, err
	}
	return decode[DeviceSessionResult](data)
}

// ProvisionDevice provisions via the deprecated top-level endpoint.
// Prefer StationProvision for station-scoped provisioning.
func (c *Client) ProvisionDevice(ctx context.Context, params ProvisionParams) (*ProvisionResult, error) {
	data, err := c.post(ctx, "/devices/provision", params)
	if err != nil {
		return nil, err
	}
	return decode[ProvisionResult](data)
}

func (c *Client) GetHardwareIDTemplates(ctx context.Context) ([]json.RawMessage, error) {
	data, err := c.get(ctx, "/hardware-id-templates")
	if err != nil {
		return nil, err
	}
	var templates []json.RawMessage
	if err := json.Unmarshal(data, &templates); err != nil {
		return nil, err
	}
	return templates, nil
}
