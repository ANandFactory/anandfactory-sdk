package anandfactory

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type Member struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"org_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Verified  bool      `json:"verified"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MemberDetail struct {
	Member   *Member         `json:"member"`
	Bindings []AccessBinding `json:"bindings"`
}

type MemberToken struct {
	ID          string     `json:"id"`
	MemberID    string     `json:"member_id"`
	DeviceLabel string     `json:"device_label"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type MemberTokenResult struct {
	Token    MemberToken `json:"token"`
	RawToken string      `json:"raw_token"`
}

type AccessBinding struct {
	ID           int64     `json:"id"`
	MemberID     string    `json:"member_id"`
	RoleID       string    `json:"role_id"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id"`
	Source       string    `json:"source"`
	CreatedAt    time.Time `json:"created_at"`
}

type CustomRole struct {
	ID           string    `json:"id"`
	OrgID        string    `json:"org_id"`
	Name         string    `json:"name"`
	Capabilities []string  `json:"capabilities"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type InviteLinkBinding struct {
	RoleID       string `json:"role_id"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
}

type InviteLink struct {
	ID        string              `json:"id"`
	OrgID     string              `json:"org_id"`
	Name      string              `json:"name"`
	Bindings  []InviteLinkBinding `json:"bindings"`
	MaxUses   int                 `json:"max_uses"`
	UseCount  int                 `json:"use_count"`
	ExpiresAt *time.Time          `json:"expires_at,omitempty"`
	CreatedBy string              `json:"created_by"`
	CreatedAt time.Time           `json:"created_at"`
}

type InviteLinkResult struct {
	Link      InviteLink `json:"link"`
	InviteURL string     `json:"invite_url"`
	RawToken  string     `json:"raw_token"`
}

type AccessAuditEntry struct {
	ID             int64           `json:"id"`
	Timestamp      time.Time       `json:"timestamp"`
	ActorID        string          `json:"actor_id"`
	ActorName      string          `json:"actor_name"`
	Action         string          `json:"action"`
	TargetMemberID string          `json:"target_member_id"`
	ResourceType   string          `json:"resource_type"`
	ResourceID     string          `json:"resource_id"`
	OldRoleID      string          `json:"old_role_id"`
	NewRoleID      string          `json:"new_role_id"`
	Source         string          `json:"source"`
	Details        json.RawMessage `json:"details,omitempty"`
}

type SystemCapabilities struct {
	Capabilities []string `json:"capabilities"`
	SystemRoles  []Role   `json:"system_roles"`
}

// --- Members ---

func (c *Client) ListMembers(ctx context.Context) ([]Member, error) {
	data, err := c.get(ctx, "/members")
	if err != nil {
		return nil, err
	}
	var out []Member
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateMember(ctx context.Context, email, name string) (*Member, error) {
	data, err := c.post(ctx, "/members", map[string]string{"email": email, "name": name})
	if err != nil {
		return nil, err
	}
	var out Member
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) GetMember(ctx context.Context, id string) (*MemberDetail, error) {
	data, err := c.get(ctx, "/members/"+id)
	if err != nil {
		return nil, err
	}
	var out MemberDetail
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) UpdateMember(ctx context.Context, id string, updates map[string]any) (*Member, error) {
	data, err := c.patch(ctx, "/members/"+id, updates)
	if err != nil {
		return nil, err
	}
	var out Member
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) DeactivateMember(ctx context.Context, id string) error {
	return c.del(ctx, "/members/"+id)
}

// --- Member tokens ---

func (c *Client) ListMemberTokens(ctx context.Context, memberID string) ([]MemberToken, error) {
	data, err := c.get(ctx, "/members/"+memberID+"/tokens")
	if err != nil {
		return nil, err
	}
	var out []MemberToken
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateMemberToken(ctx context.Context, memberID, deviceLabel string) (*MemberTokenResult, error) {
	data, err := c.post(ctx, "/members/"+memberID+"/tokens", map[string]string{"device_label": deviceLabel})
	if err != nil {
		return nil, err
	}
	var out MemberTokenResult
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) RevokeMemberToken(ctx context.Context, tokenID string) error {
	return c.del(ctx, "/member-tokens/"+tokenID)
}

// --- Access bindings ---

func (c *Client) ListMemberBindings(ctx context.Context, memberID string) ([]AccessBinding, error) {
	data, err := c.get(ctx, "/members/"+memberID+"/bindings")
	if err != nil {
		return nil, err
	}
	var out []AccessBinding
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateMemberBinding(ctx context.Context, memberID, roleID, resourceType, resourceID string) (*AccessBinding, error) {
	data, err := c.post(ctx, "/members/"+memberID+"/bindings", map[string]string{
		"role_id":       roleID,
		"resource_type": resourceType,
		"resource_id":   resourceID,
	})
	if err != nil {
		return nil, err
	}
	var out AccessBinding
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) RemoveMemberBinding(ctx context.Context, memberID, resourceType, resourceID string) error {
	body, _ := json.Marshal(map[string]string{
		"resource_type": resourceType,
		"resource_id":   resourceID,
	})
	_, err := c.do(ctx, "DELETE", "/members/"+memberID+"/bindings", bytes.NewReader(body), "application/json")
	return err
}

func (c *Client) ListResourceBindings(ctx context.Context, resourceType, resourceID string) ([]AccessBinding, error) {
	data, err := c.get(ctx, fmt.Sprintf("/resource-bindings?resource_type=%s&resource_id=%s", resourceType, resourceID))
	if err != nil {
		return nil, err
	}
	var out []AccessBinding
	return out, json.Unmarshal(data, &out)
}

// --- Custom roles ---

func (c *Client) ListCustomRoles(ctx context.Context) ([]CustomRole, error) {
	data, err := c.get(ctx, "/custom-roles")
	if err != nil {
		return nil, err
	}
	var out []CustomRole
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateCustomRole(ctx context.Context, name string, capabilities []string) (*CustomRole, error) {
	data, err := c.post(ctx, "/custom-roles", map[string]any{"name": name, "capabilities": capabilities})
	if err != nil {
		return nil, err
	}
	var out CustomRole
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) UpdateCustomRole(ctx context.Context, id string, updates map[string]any) (*CustomRole, error) {
	data, err := c.patch(ctx, "/custom-roles/"+id, updates)
	if err != nil {
		return nil, err
	}
	var out CustomRole
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) DeleteCustomRole(ctx context.Context, id string) error {
	return c.del(ctx, "/custom-roles/" + id)
}

// --- Invite links ---

func (c *Client) ListInviteLinks(ctx context.Context) ([]InviteLink, error) {
	data, err := c.get(ctx, "/invite-links")
	if err != nil {
		return nil, err
	}
	var out []InviteLink
	return out, json.Unmarshal(data, &out)
}

func (c *Client) CreateInviteLink(ctx context.Context, name string, bindings []InviteLinkBinding, maxUses, ttlHours int) (*InviteLinkResult, error) {
	data, err := c.post(ctx, "/invite-links", map[string]any{
		"name":      name,
		"bindings":  bindings,
		"max_uses":  maxUses,
		"ttl_hours": ttlHours,
	})
	if err != nil {
		return nil, err
	}
	var out InviteLinkResult
	return &out, json.Unmarshal(data, &out)
}

func (c *Client) DeleteInviteLink(ctx context.Context, id string) error {
	return c.del(ctx, "/invite-links/" + id)
}

// --- Access audit ---

func (c *Client) ListAccessAudit(ctx context.Context, filters map[string]string, limit int) ([]AccessAuditEntry, error) {
	q := fmt.Sprintf("/access-audit?limit=%d", limit)
	for k, v := range filters {
		if v != "" {
			q += "&" + k + "=" + v
		}
	}
	data, err := c.get(ctx, q)
	if err != nil {
		return nil, err
	}
	var out []AccessAuditEntry
	return out, json.Unmarshal(data, &out)
}

// --- System capabilities ---

func (c *Client) GetSystemCapabilities(ctx context.Context) (*SystemCapabilities, error) {
	data, err := c.get(ctx, "/system-capabilities")
	if err != nil {
		return nil, err
	}
	var out SystemCapabilities
	return &out, json.Unmarshal(data, &out)
}
