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
	_, err := c.patch(ctx, "/me/email", map[string]string{"email": email})
	return err
}

func (c *Client) ClearEmail(ctx context.Context) error {
	return c.del(ctx, "/me/email")
}

func (c *Client) VerifyStatus(ctx context.Context) (*VerifyStatus, error) {
	data, err := c.get(ctx, "/me/verify")
	if err != nil {
		return nil, err
	}
	return decode[VerifyStatus](data)
}

func (c *Client) ConfirmVerify(ctx context.Context, code string) error {
	_, err := c.post(ctx, "/verify/confirm", map[string]string{"code": code})
	return err
}

func (c *Client) GetStats(ctx context.Context) (*Stats, error) {
	data, err := c.get(ctx, "/stats")
	if err != nil {
		return nil, err
	}
	return decode[Stats](data)
}
