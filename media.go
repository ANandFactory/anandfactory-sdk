package anandfactory

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
)

func (c *Client) MediaSegments(ctx context.Context, uid, rootID string) ([]MediaSegment, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/media/segments?uid=%s&root_id=%s", uid, rootID))
	if err != nil {
		return nil, err
	}
	type resp struct {
		Segments []MediaSegment `json:"segments"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Segments, nil
}

func (c *Client) MediaEntries(ctx context.Context, uid, rootID string, fromMs, toMs int64) ([]MediaEntry, error) {
	path := fmt.Sprintf("/services/media/entries?uid=%s&root_id=%s", uid, rootID)
	if fromMs > 0 {
		path += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		path += fmt.Sprintf("&to=%d", toMs)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	type resp struct {
		Entries []MediaEntry `json:"entries"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Entries, nil
}

func (c *Client) MediaStatus(ctx context.Context, uid, rootID string) (*MediaStatus, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/media/status?uid=%s&root_id=%s", uid, rootID))
	if err != nil {
		return nil, err
	}
	return decode[MediaStatus](data)
}

func (c *Client) MediaTranscripts(ctx context.Context, uid, rootID string, fromMs, toMs int64) ([]MediaTranscript, error) {
	path := fmt.Sprintf("/services/media/transcripts?uid=%s&root_id=%s", uid, rootID)
	if fromMs > 0 {
		path += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		path += fmt.Sprintf("&to=%d", toMs)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	type resp struct {
		Transcripts []MediaTranscript `json:"transcripts"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Transcripts, nil
}

func (c *Client) MediaHooks(ctx context.Context, uid string) ([]MediaHookStatus, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/media/hooks?uid=%s", uid))
	if err != nil {
		return nil, err
	}
	type resp struct {
		Hooks []MediaHookStatus `json:"hooks"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Hooks, nil
}

func (c *Client) MediaHookList(ctx context.Context) ([]MediaHook, error) {
	data, err := c.get(ctx, "/services/media/hooks")
	if err != nil {
		return nil, err
	}
	type resp struct {
		Hooks []MediaHook `json:"hooks"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Hooks, nil
}

type MediaHookCreateRequest struct {
	Name            string   `json:"name"`
	URL             string   `json:"url"`
	Events          []string `json:"events,omitempty"`
	BatchIntervalMs int      `json:"batch_interval_ms,omitempty"`
}

func (c *Client) MediaHookCreate(ctx context.Context, req MediaHookCreateRequest) (*MediaHook, error) {
	data, err := c.post(ctx, "/services/media/hooks", req)
	if err != nil {
		return nil, err
	}
	return decode[MediaHook](data)
}

func (c *Client) MediaHookGet(ctx context.Context, name string) (*MediaHook, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/media/hooks/%s", name))
	if err != nil {
		return nil, err
	}
	return decode[MediaHook](data)
}

func (c *Client) MediaHookGetMetrics(ctx context.Context, name string) (*MediaHookMetrics, error) {
	data, err := c.get(ctx, fmt.Sprintf("/services/media/hooks/%s/metrics", name))
	if err != nil {
		return nil, err
	}
	type resp struct {
		Metrics MediaHookMetrics `json:"metrics"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return &r.Metrics, nil
}

func (c *Client) MediaHookDelete(ctx context.Context, name string) error {
	return c.del(ctx, fmt.Sprintf("/services/media/hooks/%s", name))
}

// --- Media ingest (offline sync) ---

type MediaSyncHelloRequest struct {
	UID     string `json:"uid"`
	RootID  string `json:"root_id"`
	SafeSeq uint64 `json:"safe_seq"`
}

type MediaSyncHelloResponse struct {
	Watermark uint64 `json:"watermark"`
}

func (c *Client) MediaSyncHello(ctx context.Context, req MediaSyncHelloRequest) (*MediaSyncHelloResponse, error) {
	data, err := c.post(ctx, "/services/media/sync", map[string]any{
		"uid": req.UID, "root_id": req.RootID, "safe_seq": req.SafeSeq,
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaSyncHelloResponse](data)
}

type MediaChunk struct {
	ChunkSeq   uint64 `json:"chunk_seq"`
	MediaType  uint8  `json:"media_type"`
	Codec      uint8  `json:"codec"`
	SampleRate uint32 `json:"sample_rate"`
	Channels   uint8  `json:"channels"`
	DurationMs uint16 `json:"duration_ms"`
	Data       string `json:"data"` // base64
}

type MediaSyncChunksRequest struct {
	UID    string       `json:"uid"`
	RootID string       `json:"root_id"`
	Chunks []MediaChunk `json:"chunks"`
}

type MediaSyncChunksResponse struct {
	SoftAck []uint64 `json:"soft_ack"`
}

func (c *Client) MediaSyncChunks(ctx context.Context, req MediaSyncChunksRequest) (*MediaSyncChunksResponse, error) {
	data, err := c.post(ctx, "/services/media/sync/chunks", map[string]any{
		"uid": req.UID, "root_id": req.RootID, "chunks": req.Chunks,
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaSyncChunksResponse](data)
}

type MediaDurableAckRequest struct {
	UID       string   `json:"uid"`
	RootID    string   `json:"root_id"`
	ChunkSeqs []uint64 `json:"chunk_seqs"`
}

type MediaDurableAckResponse struct {
	Safe []uint64 `json:"safe"`
}

func (c *Client) MediaSyncDurableAck(ctx context.Context, req MediaDurableAckRequest) (*MediaDurableAckResponse, error) {
	data, err := c.post(ctx, "/services/media/sync/durable-ack", map[string]any{
		"uid": req.UID, "root_id": req.RootID, "chunk_seqs": req.ChunkSeqs,
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaDurableAckResponse](data)
}

// MediaSyncFiles uploads a raw audio file via multipart POST (spec §10 offline transport).
func (c *Client) MediaSyncFiles(ctx context.Context, uid, rootID, relayID, codec string, sampleRate uint32, chunkSeq uint64, rootAt int64, data []byte) (*MediaSyncChunksResponse, error) {
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	w.WriteField("uid", uid)
	w.WriteField("root_id", rootID)
	w.WriteField("relay_id", relayID)
	w.WriteField("codec", codec)
	w.WriteField("sample_rate", fmt.Sprintf("%d", sampleRate))
	w.WriteField("chunk_seq", fmt.Sprintf("%d", chunkSeq))
	w.WriteField("root_at", fmt.Sprintf("%d", rootAt))
	part, err := w.CreateFormFile("file", "audio.bin")
	if err != nil {
		return nil, err
	}
	part.Write(data)
	w.Close()

	resp, err := c.postMultipart(ctx, "/services/media/sync/files", w.FormDataContentType(), body)
	if err != nil {
		return nil, err
	}
	return decode[MediaSyncChunksResponse](resp)
}

// MediaStreamEndpoint returns the WebSocket URL for live media streaming.
func (c *Client) MediaStreamEndpoint(ctx context.Context) (string, error) {
	data, err := c.get(ctx, "/services/media/stream")
	if err != nil {
		return "", err
	}
	r, err := decode[struct{ WSEndpoint string `json:"ws_endpoint"` }](data)
	if err != nil {
		return "", err
	}
	return r.WSEndpoint, nil
}

// MediaDownload downloads raw media bytes for a time range.
func (c *Client) MediaDownload(ctx context.Context, uid, rootID string, fromMs, toMs int64) ([]byte, error) {
	path := fmt.Sprintf("/services/media/download?uid=%s&root_id=%s", uid, rootID)
	if fromMs > 0 {
		path += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		path += fmt.Sprintf("&to=%d", toMs)
	}
	return c.get(ctx, path)
}

// MediaPlayback streams raw media for playback in a time range.
func (c *Client) MediaPlayback(ctx context.Context, uid, rootID string, fromMs, toMs int64) ([]byte, error) {
	path := fmt.Sprintf("/services/media/playback?uid=%s&root_id=%s", uid, rootID)
	if fromMs > 0 {
		path += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		path += fmt.Sprintf("&to=%d", toMs)
	}
	return c.get(ctx, path)
}
