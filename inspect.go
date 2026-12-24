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

type InspectHealthResult struct {
	Status   string              `json:"status"`
	Services []InspectServiceHP  `json:"services"`
}

type InspectServiceHP struct {
	Name      string  `json:"name"`
	Port      int     `json:"port"`
	Status    string  `json:"status"`
	Commit    string  `json:"commit,omitempty"`
	Version   string  `json:"version,omitempty"`
	LatencyMs float64 `json:"latency_ms"`
}

type InspectGeneric struct {
	Kind  string        `json:"kind"`
	Items []InspectKV   `json:"items"`
}

type InspectKV struct {
	Name   string  `json:"name"`
	Value  float64 `json:"value"`
	Unit   string  `json:"unit,omitempty"`
	Label  string  `json:"label,omitempty"`
	Label2 string  `json:"label2,omitempty"`
}

type InspectUptimeResult struct {
	Kind  string              `json:"kind"`
	Items []InspectUptimeEntry `json:"items"`
}

type InspectUptimeEntry struct {
	Instance  string  `json:"instance"`
	Job       string  `json:"job"`
	StartedAt string  `json:"started_at"`
	UptimeH   float64 `json:"uptime_hours"`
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

func (c *Client) InspectHealth(ctx context.Context) (*InspectHealthResult, error) {
	data, err := c.get(ctx, "/inspect/health")
	if err != nil {
		return nil, err
	}
	return decode[InspectHealthResult](data)
}

func (c *Client) InspectHost(ctx context.Context) (*InspectGeneric, error) {
	data, err := c.get(ctx, "/inspect/host")
	if err != nil {
		return nil, err
	}
	return decode[InspectGeneric](data)
}

func (c *Client) InspectPG(ctx context.Context) (*InspectGeneric, error) {
	data, err := c.get(ctx, "/inspect/pg")
	if err != nil {
		return nil, err
	}
	return decode[InspectGeneric](data)
}

func (c *Client) InspectTasks(ctx context.Context) (*InspectGeneric, error) {
	data, err := c.get(ctx, "/inspect/tasks")
	if err != nil {
		return nil, err
	}
	return decode[InspectGeneric](data)
}

func (c *Client) InspectServiceMetrics(ctx context.Context) (*InspectGeneric, error) {
	data, err := c.get(ctx, "/inspect/services")
	if err != nil {
		return nil, err
	}
	return decode[InspectGeneric](data)
}

func (c *Client) InspectUptime(ctx context.Context) (*InspectUptimeResult, error) {
	data, err := c.get(ctx, "/inspect/uptime")
	if err != nil {
		return nil, err
	}
	return decode[InspectUptimeResult](data)
}
