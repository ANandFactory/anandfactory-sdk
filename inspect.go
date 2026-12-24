package anandfactory

import (
	"context"
	"fmt"
)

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

type InspectSLAReport struct {
	Window       string `json:"window"`
	Availability struct {
		Platform float64 `json:"platform_pct"`
		Services float64 `json:"services_pct"`
		Vault    float64 `json:"vault_pct"`
	} `json:"availability"`
	API struct {
		SuccessRate   float64 `json:"success_rate_pct"`
		ServerErrRate float64 `json:"server_error_rate_pct"`
		ClientErrRate float64 `json:"client_error_rate_pct"`
		P50Ms         float64 `json:"p50_ms"`
		P95Ms         float64 `json:"p95_ms"`
		P99Ms         float64 `json:"p99_ms"`
		TotalReqs     float64 `json:"total_requests_per_sec"`
	} `json:"api"`
	Noise struct {
		Scanner   float64 `json:"scanner_reqs"`
		Crawler   float64 `json:"crawler_reqs"`
		Unmatched float64 `json:"unmatched_reqs"`
	} `json:"noise"`
	Traces struct {
		ErrorTraces int     `json:"error_traces"`
		SlowestOp   string  `json:"slowest_operation"`
		SlowestMs   float64 `json:"slowest_ms"`
	} `json:"traces"`
	Logs struct {
		Errors   int `json:"errors"`
		Warnings int `json:"warnings"`
		Panics   int `json:"panics"`
	} `json:"logs"`
	DB struct {
		SlowQueries   int     `json:"slow_queries"`
		PGErrors      int     `json:"pg_errors"`
		LargestDBMB   float64 `json:"largest_db_mb"`
		LargestDBName string  `json:"largest_db_name"`
		ActiveLocks   int     `json:"active_locks"`
	} `json:"db"`
}

type InspectLogEntry struct {
	Time      string `json:"time"`
	Level     string `json:"level"`
	Method    string `json:"method,omitempty"`
	Path      string `json:"path,omitempty"`
	Status    int    `json:"status,omitempty"`
	LatencyMs int    `json:"latency_ms,omitempty"`
	Message   string `json:"msg,omitempty"`
	Instance  string `json:"instance"`
}

type InspectLogsResult struct {
	Kind    string            `json:"kind"`
	Level   string            `json:"level"`
	Count   int               `json:"count"`
	Entries []InspectLogEntry `json:"entries"`
}

type InspectTraceEntry struct {
	TraceID    string  `json:"trace_id"`
	Operation  string  `json:"operation"`
	DurationMs float64 `json:"duration_ms"`
	Status     string  `json:"status"`
	SpanCount  int     `json:"span_count"`
}

type InspectTracesResult struct {
	Kind  string              `json:"kind"`
	Count int                 `json:"count"`
	Items []InspectTraceEntry `json:"items"`
}

type InspectDailyFinding struct {
	Severity  string `json:"severity"`
	Category  string `json:"category"`
	Title     string `json:"title"`
	Detail    string `json:"detail,omitempty"`
	Today     string `json:"today,omitempty"`
	Yesterday string `json:"yesterday,omitempty"`
	Action    string `json:"action,omitempty"`
}

type InspectDailyReport struct {
	GeneratedAt string                `json:"generated_at"`
	Findings    []InspectDailyFinding `json:"findings"`
	Score       int                   `json:"health_score"`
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

func (c *Client) InspectSLA(ctx context.Context, window, orgID string) (*InspectSLAReport, error) {
	path := "/inspect/sla"
	sep := "?"
	if window != "" {
		path += sep + "window=" + window
		sep = "&"
	}
	if orgID != "" {
		path += sep + "org_id=" + orgID
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decode[InspectSLAReport](data)
}

func (c *Client) InspectLogs(ctx context.Context, level string, limit int) (*InspectLogsResult, error) {
	path := fmt.Sprintf("/inspect/logs?level=%s&limit=%d", level, limit)
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decode[InspectLogsResult](data)
}

func (c *Client) InspectTraces(ctx context.Context, window string, limit int) (*InspectTracesResult, error) {
	path := fmt.Sprintf("/inspect/traces?window=%s&limit=%d", window, limit)
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decode[InspectTracesResult](data)
}

type InspectCatBudget struct {
	P50 int     `json:"p50_ms"`
	P95 int     `json:"p95_ms"`
	P99 int     `json:"p99_ms"`
	Err float64 `json:"error_5xx_pct"`
	CE  float64 `json:"error_4xx_pct,omitempty"`
	Avl float64 `json:"availability_pct"`
	Tmo int     `json:"timeout_ms"`
}

type InspectCatActual struct {
	P50 float64 `json:"p50_ms"`
	P95 float64 `json:"p95_ms"`
	P99 float64 `json:"p99_ms"`
	Err float64 `json:"error_5xx_pct"`
	CE  float64 `json:"error_4xx_pct"`
	RPS float64 `json:"req_per_sec"`
}

type InspectCatViolation struct {
	Metric string `json:"metric"`
	Budget string `json:"budget"`
	Actual string `json:"actual"`
}

type InspectCategoryStatus struct {
	Name       string                `json:"name"`
	Persona    string                `json:"persona"`
	Routes     []string              `json:"routes"`
	Budget     InspectCatBudget      `json:"budget"`
	Actual     InspectCatActual      `json:"actual"`
	Violations []InspectCatViolation `json:"violations,omitempty"`
	Status     string                `json:"status"`
}

type InspectCategoriesResult struct {
	Kind       string                  `json:"kind"`
	Categories []InspectCategoryStatus `json:"categories"`
}

func (c *Client) InspectCategories(ctx context.Context) (*InspectCategoriesResult, error) {
	data, err := c.get(ctx, "/inspect/categories")
	if err != nil {
		return nil, err
	}
	return decode[InspectCategoriesResult](data)
}

func (c *Client) InspectDaily(ctx context.Context, orgID string) (*InspectDailyReport, error) {
	path := "/inspect/daily"
	if orgID != "" {
		path += "?org_id=" + orgID
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decode[InspectDailyReport](data)
}

type InspectTranscribeReport struct {
	Window      string                      `json:"window"`
	Provider    InspectTranscribeProvider    `json:"provider"`
	Total       int64                       `json:"total_requests"`
	OK          int64                       `json:"ok"`
	Errors      int64                       `json:"errors"`
	SuccessRate float64                     `json:"success_rate_pct"`
	AvgMs       float64                     `json:"avg_ms"`
	P50Ms       float64                     `json:"p50_ms"`
	P95Ms       float64                     `json:"p95_ms"`
	P99Ms       float64                     `json:"p99_ms"`
	LastRequest *string                     `json:"last_request"`
	ByOrg       []InspectTranscribeOrgUsage `json:"by_org"`
	TopErrors   []InspectTranscribeError    `json:"top_errors"`
}

type InspectTranscribeProvider struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	BaseURL     string `json:"base_url"`
	Model       string `json:"model"`
	UpstreamOK  bool   `json:"upstream_ok"`
	UpstreamMs  int    `json:"upstream_ms"`
	UpstreamErr string `json:"upstream_error,omitempty"`
}

type InspectTranscribeOrgUsage struct {
	OrgID    string  `json:"org_id"`
	OrgName  string  `json:"org_name"`
	Requests int64   `json:"requests"`
	Errors   int64   `json:"errors"`
	AvgMs    float64 `json:"avg_ms"`
	P95Ms    float64 `json:"p95_ms"`
}

type InspectTranscribeError struct {
	Detail string `json:"detail"`
	Count  int64  `json:"count"`
}

func (c *Client) InspectTranscribe(ctx context.Context, window string) (*InspectTranscribeReport, error) {
	path := "/inspect/transcribe"
	if window != "" {
		path += "?window=" + window
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	return decode[InspectTranscribeReport](data)
}
