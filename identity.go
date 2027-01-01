package anandfactory

import "context"

func (c *Client) WhoAmI(ctx context.Context) (*Identity, error) {
	data, err := c.get(ctx, "/me")
	if err != nil {
		return nil, err
	}
	return decode[Identity](data)
}

func (c *Client) SetEmail(ctx context.Context, email string) error {
	_, err := c.patch(ctx, "/auth/email", map[string]string{"email": email})
	return err
}

func (c *Client) ClearEmail(ctx context.Context) error {
	return c.del(ctx, "/auth/email")
}

func (c *Client) VerifyStatus(ctx context.Context) (*VerifyStatus, error) {
	data, err := c.get(ctx, "/auth/verify")
	if err != nil {
		return nil, err
	}
	return decode[VerifyStatus](data)
}

func (c *Client) ConfirmVerify(ctx context.Context, code, email string) error {
	_, err := c.post(ctx, "/auth/confirm", map[string]string{"code": code, "email": email})
	return err
}

func (c *Client) RequestLogin(ctx context.Context, email string) (*LoginRequest, error) {
	data, err := c.post(ctx, "/auth/login", map[string]string{"email": email})
	if err != nil {
		return nil, err
	}
	return decode[LoginRequest](data)
}

func (c *Client) CheckLogin(ctx context.Context, code string) (*LoginCheck, error) {
	data, err := c.get(ctx, "/auth/login/check/"+code)
	if err != nil {
		return nil, err
	}
	return decode[LoginCheck](data)
}

func (c *Client) GetStats(ctx context.Context) (*Stats, error) {
	data, err := c.get(ctx, "/stats")
	if err != nil {
		return nil, err
	}
	return decode[Stats](data)
}
