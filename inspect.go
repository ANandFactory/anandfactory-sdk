package anandfactory

import "context"

type InspectResult struct {
	Kind  string        `json:"kind"`
	Items []InspectItem `json:"items"`
}

type InspectItem struct {
	Method     string  `json:"method,omitempty"`
	Route      string  `json:"route,omitempty"`
	Status     string  `json:"status,omitempty"`
	Value      float64 `json:"value,omitempty"`
	Query      string  `json:"query,omitempty"`
	DurationMs float64 `json:"duration_ms,omitempty"`
	Calls      int     `json:"calls,omitempty"`
	AvgMs      float64 `json:"avg_ms,omitempty"`
	TotalMs    float64 `json:"total_ms,omitempty"`
	Count      int     `json:"count,omitempty"`
	Message    string  `json:"message,omitempty"`
}

type InspectSummary struct {
	Traffic   InspectResult `json:"traffic"`
	Latency   InspectResult `json:"latency"`
	APIErrors InspectResult `json:"api_errors"`
	DBErrors  InspectResult `json:"db_errors"`
}

func (c *Client) InspectAPITraffic(ctx context.Context) (*InspectResult, error) {
	data, err := c.get(ctx, "/inspect/api-traffic")
	if err != nil {
		return nil, err
	}
	return decode[InspectResult](data)
}

func (c *Client) InspectAPILatency(ctx context.Context) (*InspectResult, error) {
	data, err := c.get(ctx, "/inspect/api-latency")
	if err != nil {
		return nil, err
	}
	return decode[InspectResult](data)
}

func (c *Client) InspectAPIErrors(ctx context.Context) (*InspectResult, error) {
	data, err := c.get(ctx, "/inspect/api-errors")
	if err != nil {
		return nil, err
	}
	return decode[InspectResult](data)
}

func (c *Client) InspectDBErrors(ctx context.Context) (*InspectResult, error) {
	data, err := c.get(ctx, "/inspect/db-errors")
	if err != nil {
		return nil, err
	}
	return decode[InspectResult](data)
}

func (c *Client) InspectDBSlow(ctx context.Context) (*InspectResult, error) {
	data, err := c.get(ctx, "/inspect/db-slow")
	if err != nil {
		return nil, err
	}
	return decode[InspectResult](data)
}

func (c *Client) InspectDBHot(ctx context.Context) (*InspectResult, error) {
	data, err := c.get(ctx, "/inspect/db-hot")
	if err != nil {
		return nil, err
	}
	return decode[InspectResult](data)
}

func (c *Client) InspectSummary(ctx context.Context) (*InspectSummary, error) {
	data, err := c.get(ctx, "/inspect/summary")
	if err != nil {
		return nil, err
	}
	return decode[InspectSummary](data)
}
