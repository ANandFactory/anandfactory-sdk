package anandfactory

import "context"

func (c *Client) ListRevisions(ctx context.Context, productID string, opts *ListOptions) ([]Revision, error) {
	data, err := c.get(ctx, appendListQuery("/products/"+productID+"/revisions", opts))
	if err != nil {
		return nil, err
	}
	return decodeList[Revision](data)
}

type RevisionDetail struct {
	Revision Revision       `json:"revision"`
	Programs []Program      `json:"programs"`
	Files    []RevisionFile `json:"files"`
}

func (c *Client) GetRevision(ctx context.Context, id string) (*Revision, error) {
	data, err := c.get(ctx, "/revisions/"+id)
	if err != nil {
		return nil, err
	}
	detail, err := decode[RevisionDetail](data)
	if err != nil {
		return nil, err
	}
	return &detail.Revision, nil
}

func (c *Client) GetRevisionDetail(ctx context.Context, id string) (*RevisionDetail, error) {
	data, err := c.get(ctx, "/revisions/"+id)
	if err != nil {
		return nil, err
	}
	return decode[RevisionDetail](data)
}

func (c *Client) CreateRevision(ctx context.Context, productID, name string) (*Revision, error) {
	data, err := c.post(ctx, "/products/"+productID+"/revisions", map[string]string{"name": name})
	if err != nil {
		return nil, err
	}
	return decode[Revision](data)
}

type CreateRevisionFromPatchesParams struct {
	Name           string   `json:"name"`
	FromRevisionID string   `json:"from_revision_id"`
	PatchIDs       []string `json:"patch_ids"`
}

type RevisionFromPatchesResult struct {
	Revision Revision       `json:"revision"`
	Files    []RevisionFile `json:"files"`
}

func (c *Client) CreateRevisionFromPatches(ctx context.Context, productID string, params CreateRevisionFromPatchesParams) (*RevisionFromPatchesResult, error) {
	data, err := c.post(ctx, "/products/"+productID+"/revisions", params)
	if err != nil {
		return nil, err
	}
	return decode[RevisionFromPatchesResult](data)
}

func (c *Client) GetRevisionChangelog(ctx context.Context, id string) ([]ChangelogEntry, error) {
	data, err := c.get(ctx, "/revisions/"+id+"/changelog")
	if err != nil {
		return nil, err
	}
	type changelogResp struct {
		Changelog []ChangelogEntry `json:"changelog"`
	}
	resp, err := decode[changelogResp](data)
	if err != nil {
		return nil, err
	}
	return resp.Changelog, nil
}

func (c *Client) LockRevision(ctx context.Context, id string) (*Revision, error) {
	locked := true
	return c.UpdateRevision(ctx, id, RevisionUpdateParams{Locked: &locked})
}

type RevisionUpdateParams struct {
	Name   string  `json:"name,omitempty"`
	Stage  *string `json:"stage,omitempty"`
	Locked *bool   `json:"locked,omitempty"`
}

func (c *Client) UpdateRevision(ctx context.Context, id string, params RevisionUpdateParams) (*Revision, error) {
	data, err := c.put(ctx, "/revisions/"+id, params)
	if err != nil {
		return nil, err
	}
	return decode[Revision](data)
}

func (c *Client) DraftRevision(ctx context.Context, id string) (*Revision, error) {
	s := "draft"
	return c.UpdateRevision(ctx, id, RevisionUpdateParams{Stage: &s})
}

func (c *Client) ArchiveRevision(ctx context.Context, id string) (*Revision, error) {
	s := "archived"
	return c.UpdateRevision(ctx, id, RevisionUpdateParams{Stage: &s})
}

func (c *Client) UnarchiveRevision(ctx context.Context, id string) (*Revision, error) {
	s := ""
	return c.UpdateRevision(ctx, id, RevisionUpdateParams{Stage: &s})
}

func (c *Client) DeleteRevision(ctx context.Context, id string) error {
	return c.del(ctx, "/revisions/"+id)
}

func (c *Client) ListRevisionPrograms(ctx context.Context, revisionID string, opts *ListOptions) ([]Program, error) {
	data, err := c.get(ctx, appendListQuery("/revisions/"+revisionID+"/programs", opts))
	if err != nil {
		return nil, err
	}
	return decodeList[Program](data)
}

func (c *Client) AssignRevisionProgram(ctx context.Context, revisionID, programID string) error {
	_, err := c.post(ctx, "/revisions/"+revisionID+"/programs/"+programID, nil)
	return err
}

func (c *Client) UnassignRevisionProgram(ctx context.Context, revisionID, programID string) error {
	return c.del(ctx, "/revisions/"+revisionID+"/programs/"+programID)
}
