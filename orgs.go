package anandfactory

import (
	"context"
	"encoding/json"
)

func (c *Client) ListOrgs(ctx context.Context, opts *ListOptions) ([]Org, error) {
	data, err := c.get(ctx, appendListQuery("/orgs", opts))
	if err != nil {
		return nil, err
	}
	return decodeList[Org](data)
}

func (c *Client) GetOrg(ctx context.Context, id string) (*Org, error) {
	data, err := c.get(ctx, "/orgs/"+id)
	if err != nil {
		return nil, err
	}
	return decode[Org](data)
}

func (c *Client) CreateOrg(ctx context.Context, name string) (*Org, error) {
	data, err := c.post(ctx, "/orgs", map[string]string{"name": name})
	if err != nil {
		return nil, err
	}
	return decode[Org](data)
}

// RegenOrgToken regenerates the org's API token. Returns the new plaintext token.
func (c *Client) RegenOrgToken(ctx context.Context, orgID string) (string, error) {
	data, err := c.post(ctx, "/orgs/"+orgID+"/regen", nil)
	if err != nil {
		return "", err
	}
	var resp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", err
	}
	return resp.Token, nil
}

func (c *Client) UploadOrgLogo(ctx context.Context, orgID, filePath string) error {
	_, err := c.uploadFile(ctx, "/orgs/"+orgID+"/logo", "logo", filePath, nil)
	return err
}

func (c *Client) DeleteOrg(ctx context.Context, id string) error {
	return c.del(ctx, "/orgs/"+id)
}

func (c *Client) UpdateOrg(ctx context.Context, id string, updates map[string]any) error {
	_, err := c.patch(ctx, "/orgs/"+id, updates)
	return err
}

type OrgManufacturer struct {
	ManufacturerOrgID   string `json:"manufacturer_org_id"`
	ManufacturerOrgName string `json:"manufacturer_org_name"`
	BrandOrgID          string `json:"brand_org_id"`
	BrandOrgName        string `json:"brand_org_name"`
	MfgCode             string `json:"mfg_code"`
	CreatedAt           string `json:"created_at"`
}

func (c *Client) ListOrgManufacturers(ctx context.Context, orgID string) ([]OrgManufacturer, error) {
	data, err := c.get(ctx, "/orgs/"+orgID+"/manufacturers")
	if err != nil {
		return nil, err
	}
	return decodeList[OrgManufacturer](data)
}

func (c *Client) AddOrgManufacturer(ctx context.Context, orgID, otherOrgID, role, mfgCode string) error {
	_, err := c.post(ctx, "/orgs/"+orgID+"/manufacturers", map[string]string{
		"other_org_id": otherOrgID,
		"role":         role,
		"mfg_code":     mfgCode,
	})
	return err
}

func (c *Client) RemoveOrgManufacturer(ctx context.Context, orgID, otherOrgID string) error {
	return c.del(ctx, "/orgs/"+orgID+"/manufacturers/"+otherOrgID)
}

func (c *Client) GetOrgStorage(ctx context.Context, orgID string) (*OrgStorageConfig, error) {
	data, err := c.get(ctx, "/orgs/"+orgID+"/storage")
	if err != nil {
		return nil, err
	}
	return decode[OrgStorageConfig](data)
}

func (c *Client) SetOrgStorage(ctx context.Context, orgID string, req OrgStorageSetRequest) error {
	_, err := c.put(ctx, "/orgs/"+orgID+"/storage", req)
	return err
}

func (c *Client) DeleteOrgStorage(ctx context.Context, orgID string) error {
	return c.del(ctx, "/orgs/"+orgID+"/storage")
}

func (c *Client) TestOrgStorage(ctx context.Context, orgID string) (*OrgStorageTestResult, error) {
	data, err := c.post(ctx, "/orgs/"+orgID+"/storage/test", nil)
	if err != nil {
		return nil, err
	}
	return decode[OrgStorageTestResult](data)
}

func (c *Client) GetOrgStorageFailover(ctx context.Context, orgID string, pendingOnly bool) (*OrgStorageFailoverStatus, error) {
	path := "/orgs/" + orgID + "/storage/failover"
	if pendingOnly {
		path += "?pending=true"
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decode[OrgStorageFailoverStatus](data)
}

func (c *Client) MigrateOrgStorage(ctx context.Context, orgID string) (*OrgStorageMigrateResult, error) {
	data, err := c.post(ctx, "/orgs/"+orgID+"/storage/migrate", nil)
	if err != nil {
		return nil, err
	}
	return decode[OrgStorageMigrateResult](data)
}
