package anandfactory

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"strings"
)

func (c *Client) ensureMediaSession(ctx context.Context, rootID string) (*cachedSession, error) {
	return c.ensureSession(ctx, "media", "", rootID)
}

type MediaDevice struct {
	RootID    string `json:"root_id"`
	Watermark uint64 `json:"watermark"`
}

func (c *Client) MediaDevices(ctx context.Context) ([]MediaDevice, error) {
	data, err := c.get(ctx, "/services/media/devices")
	if err != nil {
		return nil, err
	}
	type resp struct {
		Devices []MediaDevice `json:"devices"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Devices, nil
}

func (c *Client) MediaSegments(ctx context.Context, rootID string) ([]MediaSegment, error) {
	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		data, err := c.getViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/segments", rootID))
		if err == nil {
			type resp struct{ Segments []MediaSegment `json:"segments"` }
			r, _ := decode[resp](data)
			if r != nil {
				return r.Segments, nil
			}
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	data, err := c.get(ctx, fmt.Sprintf("/services/media/segments?root_id=%s", rootID))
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

func (c *Client) MediaEntries(ctx context.Context, rootID string, fromMs, toMs int64) ([]MediaEntry, error) {
	directPath := fmt.Sprintf("/media/%s/entries", rootID)
	if fromMs > 0 || toMs > 0 {
		directPath += "?"
		if fromMs > 0 {
			directPath += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				directPath += "&"
			}
		}
		if toMs > 0 {
			directPath += fmt.Sprintf("to=%d", toMs)
		}
	}
	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		data, err := c.getViaEndpoint(ctx, sess, directPath)
		if err == nil {
			type resp struct{ Entries []MediaEntry `json:"entries"` }
			r, _ := decode[resp](data)
			if r != nil {
				return r.Entries, nil
			}
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	proxyPath := fmt.Sprintf("/services/media/entries?root_id=%s", rootID)
	if fromMs > 0 {
		proxyPath += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		proxyPath += fmt.Sprintf("&to=%d", toMs)
	}
	data, err := c.get(ctx, proxyPath)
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

func (c *Client) MediaStatus(ctx context.Context, rootID string) (*MediaStatus, error) {
	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		data, err := c.getViaEndpoint(ctx, sess, fmt.Sprintf("/status/%s", rootID))
		if err == nil {
			return decode[MediaStatus](data)
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	data, err := c.get(ctx, fmt.Sprintf("/services/media/status?root_id=%s", rootID))
	if err != nil {
		return nil, err
	}
	return decode[MediaStatus](data)
}

func (c *Client) MediaTranscripts(ctx context.Context, rootID string, fromMs, toMs int64) ([]MediaTranscript, error) {
	directPath := fmt.Sprintf("/transcripts/%s", rootID)
	if fromMs > 0 || toMs > 0 {
		directPath += "?"
		if fromMs > 0 {
			directPath += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				directPath += "&"
			}
		}
		if toMs > 0 {
			directPath += fmt.Sprintf("to=%d", toMs)
		}
	}
	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		data, err := c.getViaEndpoint(ctx, sess, directPath)
		if err == nil {
			type resp struct{ Transcripts []MediaTranscript `json:"transcripts"` }
			r, _ := decode[resp](data)
			if r != nil {
				return r.Transcripts, nil
			}
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	proxyPath := fmt.Sprintf("/services/media/transcripts?root_id=%s", rootID)
	if fromMs > 0 {
		proxyPath += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		proxyPath += fmt.Sprintf("&to=%d", toMs)
	}
	data, err := c.get(ctx, proxyPath)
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

func (c *Client) MediaHooks(ctx context.Context) ([]MediaHookStatus, error) {
	data, err := c.get(ctx, "/services/media/hooks")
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
	RootID  string `json:"root_id"`
	SafeSeq uint64 `json:"safe_seq"`
}

type MediaSyncHelloResponse struct {
	Watermark uint64 `json:"watermark"`
}

func (c *Client) MediaSyncHello(ctx context.Context, req MediaSyncHelloRequest) (*MediaSyncHelloResponse, error) {
	body := map[string]any{"root_id": req.RootID, "safe_seq": req.SafeSeq}
	if sess, err := c.ensureMediaSession(ctx, req.RootID); err == nil {
		data, err := c.postViaEndpoint(ctx, sess, "/sync", body)
		if err == nil {
			return decode[MediaSyncHelloResponse](data)
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	data, err := c.post(ctx, "/services/media/sync", body)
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
	RootID string       `json:"root_id"`
	Chunks []MediaChunk `json:"chunks"`
}

type MediaSyncChunksResponse struct {
	SoftAck []uint64 `json:"soft_ack"`
}

func (c *Client) MediaSyncChunks(ctx context.Context, req MediaSyncChunksRequest) (*MediaSyncChunksResponse, error) {
	body := map[string]any{"root_id": req.RootID, "chunks": req.Chunks}
	if sess, err := c.ensureMediaSession(ctx, req.RootID); err == nil {
		data, err := c.postViaEndpoint(ctx, sess, "/sync/chunks", body)
		if err == nil {
			return decode[MediaSyncChunksResponse](data)
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	data, err := c.post(ctx, "/services/media/sync/chunks", body)
	if err != nil {
		return nil, err
	}
	return decode[MediaSyncChunksResponse](data)
}

type MediaDurableAckRequest struct {
	RootID    string   `json:"root_id"`
	ChunkSeqs []uint64 `json:"chunk_seqs"`
}

type MediaDurableAckResponse struct {
	Safe []uint64 `json:"safe"`
}

func (c *Client) MediaSyncDurableAck(ctx context.Context, req MediaDurableAckRequest) (*MediaDurableAckResponse, error) {
	body := map[string]any{"root_id": req.RootID, "chunk_seqs": req.ChunkSeqs}
	if sess, err := c.ensureMediaSession(ctx, req.RootID); err == nil {
		data, err := c.postViaEndpoint(ctx, sess, "/sync/durable-ack", body)
		if err == nil {
			return decode[MediaDurableAckResponse](data)
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	data, err := c.post(ctx, "/services/media/sync/durable-ack", body)
	if err != nil {
		return nil, err
	}
	return decode[MediaDurableAckResponse](data)
}

func (c *Client) MediaSyncFiles(ctx context.Context, rootID, relayID, codec string, sampleRate uint32, chunkSeq uint64, rootAt int64, data []byte) (*MediaSyncChunksResponse, error) {
	buildBody := func() (*bytes.Buffer, string) {
		body := &bytes.Buffer{}
		w := multipart.NewWriter(body)
		w.WriteField("root_id", rootID)
		w.WriteField("relay_id", relayID)
		w.WriteField("codec", codec)
		w.WriteField("sample_rate", fmt.Sprintf("%d", sampleRate))
		w.WriteField("chunk_seq", fmt.Sprintf("%d", chunkSeq))
		w.WriteField("root_at", fmt.Sprintf("%d", rootAt))
		part, _ := w.CreateFormFile("file", "audio.bin")
		part.Write(data)
		w.Close()
		return body, w.FormDataContentType()
	}

	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		body, ct := buildBody()
		resp, err := c.doViaEndpoint(ctx, sess, "POST", "/sync/files", body, ct)
		if err == nil {
			return decode[MediaSyncChunksResponse](resp)
		}
		if !isAuthError(err) {
			return nil, err
		}
	}

	body, ct := buildBody()
	resp, err := c.postMultipart(ctx, "/services/media/sync/files", ct, body)
	if err != nil {
		return nil, err
	}
	return decode[MediaSyncChunksResponse](resp)
}

func (c *Client) MediaStreamEndpoint(ctx context.Context, rootID string) (string, error) {
	if rootID != "" {
		if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
			wsBase := sess.Endpoint
			wsBase = strings.Replace(wsBase, "https://", "wss://", 1)
			wsBase = strings.Replace(wsBase, "http://", "ws://", 1)
			return wsBase + "/stream", nil
		}
	}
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

func (c *Client) MediaDownload(ctx context.Context, rootID string, fromMs, toMs int64) ([]byte, error) {
	directPath := fmt.Sprintf("/media/%s/download", rootID)
	if fromMs > 0 || toMs > 0 {
		directPath += "?"
		if fromMs > 0 {
			directPath += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				directPath += "&"
			}
		}
		if toMs > 0 {
			directPath += fmt.Sprintf("to=%d", toMs)
		}
	}
	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		data, err := c.getViaEndpoint(ctx, sess, directPath)
		if err == nil {
			return data, nil
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	proxyPath := fmt.Sprintf("/services/media/download?root_id=%s", rootID)
	if fromMs > 0 {
		proxyPath += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		proxyPath += fmt.Sprintf("&to=%d", toMs)
	}
	return c.get(ctx, proxyPath)
}

func (c *Client) MediaPlayback(ctx context.Context, rootID string, fromMs, toMs int64) ([]byte, error) {
	directPath := fmt.Sprintf("/media/%s/stream", rootID)
	if fromMs > 0 || toMs > 0 {
		directPath += "?"
		if fromMs > 0 {
			directPath += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				directPath += "&"
			}
		}
		if toMs > 0 {
			directPath += fmt.Sprintf("to=%d", toMs)
		}
	}
	if sess, err := c.ensureMediaSession(ctx, rootID); err == nil {
		data, err := c.getViaEndpoint(ctx, sess, directPath)
		if err == nil {
			return data, nil
		}
		if !isAuthError(err) {
			return nil, err
		}
	}
	proxyPath := fmt.Sprintf("/services/media/playback?root_id=%s", rootID)
	if fromMs > 0 {
		proxyPath += fmt.Sprintf("&from=%d", fromMs)
	}
	if toMs > 0 {
		proxyPath += fmt.Sprintf("&to=%d", toMs)
	}
	return c.get(ctx, proxyPath)
}
