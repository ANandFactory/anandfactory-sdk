package anandfactory

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Media type constants.
const (
	MediaTypeAudio uint8 = 0
	MediaTypeVideo uint8 = 1
)

// Audio codec constants.
const (
	CodecOpus      uint8 = 0
	CodecOpusFS320 uint8 = 1
	CodecPCM16     uint8 = 2
	CodecPCM8      uint8 = 3
	CodecMulaw     uint8 = 4
	CodecAAC       uint8 = 5
	CodecLC3       uint8 = 6
)

// Video codec constants.
const (
	CodecH264  uint8 = 16
	CodecH265  uint8 = 17
	CodecMJPEG uint8 = 18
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
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/segments", rootID))
	})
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
	path := fmt.Sprintf("/media/%s/entries", rootID)
	if fromMs > 0 || toMs > 0 {
		path += "?"
		if fromMs > 0 {
			path += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				path += "&"
			}
		}
		if toMs > 0 {
			path += fmt.Sprintf("to=%d", toMs)
		}
	}
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, path)
	})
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
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/status/%s", rootID))
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaStatus](data)
}

func (c *Client) MediaTranscripts(ctx context.Context, rootID string, fromMs, toMs int64) ([]MediaTranscript, error) {
	path := fmt.Sprintf("/transcripts/%s", rootID)
	if fromMs > 0 || toMs > 0 {
		path += "?"
		if fromMs > 0 {
			path += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				path += "&"
			}
		}
		if toMs > 0 {
			path += fmt.Sprintf("to=%d", toMs)
		}
	}
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, path)
	})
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

// Hook CRUD — direct to media engine via session.

func (c *Client) MediaHookList(ctx context.Context) ([]MediaHook, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, "/hooks")
	})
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
	Name            string          `json:"name"`
	URL             string          `json:"url"`
	Events          []string        `json:"events,omitempty"`
	Lanes           []int           `json:"lanes,omitempty"`
	Emits           []MediaEmitRule `json:"emits,omitempty"`
	BatchIntervalMs int             `json:"batch_interval_ms,omitempty"`
}

func (c *Client) MediaHookCreate(ctx context.Context, req MediaHookCreateRequest) (*MediaHook, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, "/hooks", req)
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaHook](data)
}

func (c *Client) MediaHookGet(ctx context.Context, name string) (*MediaHook, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/hooks/%s", name))
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaHook](data)
}

func (c *Client) MediaHookGetMetrics(ctx context.Context, name string) (*MediaHookMetrics, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/hooks/%s/metrics", name))
	})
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
	_, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return nil, c.deleteViaEndpoint(ctx, sess, fmt.Sprintf("/hooks/%s", name))
	})
	return err
}

func (c *Client) MediaHookSubscribers(ctx context.Context, hookName string) ([]MediaHookSubscriber, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/hooks/%s/subscribers", hookName))
	})
	if err != nil {
		return nil, err
	}
	type resp struct {
		Subscribers []MediaHookSubscriber `json:"subscribers"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Subscribers, nil
}

func (c *Client) MediaHookSubscribe(ctx context.Context, hookName, event, targetHook string) error {
	payload := map[string]string{"event": event, "hook": targetHook}
	_, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, fmt.Sprintf("/hooks/%s/subscribers", hookName), payload)
	})
	return err
}

func (c *Client) MediaHookUnsubscribe(ctx context.Context, hookName, targetHook string) error {
	_, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return nil, c.deleteViaEndpoint(ctx, sess, fmt.Sprintf("/hooks/%s/subscribers/%s", hookName, targetHook))
	})
	return err
}

// Share CRUD — per-device share management.

func (c *Client) MediaShareList(ctx context.Context, rootID string) ([]MediaShare, error) {
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/shares", rootID))
	})
	if err != nil {
		return nil, err
	}
	type resp struct {
		Shares []MediaShare `json:"shares"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Shares, nil
}

func (c *Client) MediaShareCreate(ctx context.Context, rootID string, req MediaShareCreateRequest) (*MediaShare, error) {
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/shares", rootID), req)
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaShare](data)
}

func (c *Client) MediaShareRevoke(ctx context.Context, rootID, shareID string) error {
	_, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return nil, c.deleteViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/shares/%s", rootID, shareID))
	})
	return err
}

func (c *Client) MediaShareMetrics(ctx context.Context, rootID, shareID string) (*MediaShareMetrics, error) {
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/shares/%s/metrics", rootID, shareID))
	})
	if err != nil {
		return nil, err
	}
	type resp struct {
		Metrics MediaShareMetrics `json:"metrics"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return &r.Metrics, nil
}

func (c *Client) MediaStreamEndpoint(ctx context.Context, rootID string) (string, error) {
	if rootID != "" {
		sess, err := c.ensureMediaSession(ctx, rootID)
		if err == nil {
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
	path := fmt.Sprintf("/media/%s/download", rootID)
	if fromMs > 0 || toMs > 0 {
		path += "?"
		if fromMs > 0 {
			path += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				path += "&"
			}
		}
		if toMs > 0 {
			path += fmt.Sprintf("to=%d", toMs)
		}
	}
	return c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, path)
	})
}

func (c *Client) MediaPlayback(ctx context.Context, rootID string, fromMs, toMs int64) ([]byte, error) {
	path := fmt.Sprintf("/media/%s/stream", rootID)
	if fromMs > 0 || toMs > 0 {
		path += "?"
		if fromMs > 0 {
			path += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				path += "&"
			}
		}
		if toMs > 0 {
			path += fmt.Sprintf("to=%d", toMs)
		}
	}
	return c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, path)
	})
}

// --- HLS streaming ---

func (c *Client) MediaHLSPlaylistURL(ctx context.Context, rootID string, fromMs, toMs int64) (string, error) {
	sess, err := c.ensureMediaSession(ctx, rootID)
	if err != nil {
		return "", err
	}
	u := sess.Endpoint + fmt.Sprintf("/media/%s/hls/playlist.m3u8", rootID)
	if fromMs > 0 || toMs > 0 {
		u += "?"
		if fromMs > 0 {
			u += fmt.Sprintf("from=%d", fromMs)
			if toMs > 0 {
				u += "&"
			}
		}
		if toMs > 0 {
			u += fmt.Sprintf("to=%d", toMs)
		}
	}
	return u, nil
}

// --- Async export ---

func (c *Client) MediaExportCreate(ctx context.Context, rootID string, fromMs, toMs int64, format, source string) (*MediaExportTask, error) {
	body := map[string]any{"from": fromMs, "to": toMs, "format": format}
	if source != "" {
		body["source"] = source
	}
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/export", rootID), body)
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaExportTask](data)
}

func (c *Client) MediaExportStatus(ctx context.Context, rootID, taskID string) (*MediaExportTask, error) {
	data, err := c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/export/%s", rootID, taskID))
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaExportTask](data)
}

func (c *Client) MediaExportDownload(ctx context.Context, rootID, taskID string) ([]byte, error) {
	return c.sessionDo(ctx, "media", "", rootID, func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/media/%s/export/%s/download", rootID, taskID))
	})
}

// --- Transcode Endpoints ---

type MediaTranscodeStatusResponse struct {
	Configured bool            `json:"configured"`
	Active     bool            `json:"active"`
	StreamURL  string          `json:"stream_url,omitempty"`
	Error      string          `json:"error,omitempty"`
	Hook       json.RawMessage `json:"hook,omitempty"`
}

type MediaTranscodeActivateResponse struct {
	Status    string `json:"status"`
	Hook      string `json:"hook"`
	NotifyURL string `json:"notify_url,omitempty"`
}

func (c *Client) MediaTranscodeActivate(ctx context.Context) (*MediaTranscodeActivateResponse, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, "/transcode/activate", nil)
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaTranscodeActivateResponse](data)
}

func (c *Client) MediaTranscodeDeactivate(ctx context.Context) (*MediaTranscodeActivateResponse, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, "/transcode/deactivate", nil)
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaTranscodeActivateResponse](data)
}

func (c *Client) MediaTranscodeStatus(ctx context.Context) (*MediaTranscodeStatusResponse, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, "/transcode/status")
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaTranscodeStatusResponse](data)
}

func (c *Client) MediaTranscodeEndpointList(ctx context.Context) ([]MediaTranscodeEndpoint, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, "/transcode/endpoints")
	})
	if err != nil {
		return nil, err
	}
	type resp struct {
		Endpoints []MediaTranscodeEndpoint `json:"endpoints"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Endpoints, nil
}

func (c *Client) MediaTranscodeEndpointCreate(ctx context.Context, req MediaTranscodeEndpointCreateRequest) (*MediaTranscodeEndpoint, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.postViaEndpoint(ctx, sess, "/transcode/endpoints", req)
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaTranscodeEndpoint](data)
}

func (c *Client) MediaTranscodeEndpointGet(ctx context.Context, name string) (*MediaTranscodeEndpoint, error) {
	data, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return c.getViaEndpoint(ctx, sess, fmt.Sprintf("/transcode/endpoints/%s", name))
	})
	if err != nil {
		return nil, err
	}
	return decode[MediaTranscodeEndpoint](data)
}

func (c *Client) MediaTranscodeEndpointDelete(ctx context.Context, name string) error {
	_, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		return nil, c.deleteViaEndpoint(ctx, sess, fmt.Sprintf("/transcode/endpoints/%s", name))
	})
	return err
}

func (c *Client) MediaTranscodeEndpointEnable(ctx context.Context, name string) error {
	_, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		_, e := c.postViaEndpoint(ctx, sess, fmt.Sprintf("/transcode/endpoints/%s/enable", name), nil)
		return nil, e
	})
	return err
}

func (c *Client) MediaTranscodeEndpointDisable(ctx context.Context, name string) error {
	_, err := c.sessionDo(ctx, "media", "", "", func(sess *cachedSession) ([]byte, error) {
		_, e := c.postViaEndpoint(ctx, sess, fmt.Sprintf("/transcode/endpoints/%s/disable", name), nil)
		return nil, e
	})
	return err
}

// MediaStreamSession returns the WebSocket endpoint URL and session token for
// streaming media to the given device. Use with the stream sub-package:
//
//	provider := stream.ClientAdapter{SessionFunc: client.MediaStreamSession}
//	conn, err := stream.Dial(ctx, &provider, "OMI-SERIAL", nil)
func (c *Client) MediaStreamSession(ctx context.Context, rootID string) (endpoint, token string, err error) {
	sess, err := c.ensureMediaSession(ctx, rootID)
	if err != nil {
		return "", "", err
	}
	return sess.Endpoint, sess.Token, nil
}

func (c *Client) MediaRecordingList(ctx context.Context, rootID, status string, limit int) ([]MediaRecording, error) {
	path := fmt.Sprintf("/services/media/recordings?root_id=%s", rootID)
	if status != "" {
		path += "&status=" + status
	}
	if limit > 0 {
		path += fmt.Sprintf("&limit=%d", limit)
	}
	data, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	type resp struct {
		Recordings []MediaRecording `json:"recordings"`
	}
	r, err := decode[resp](data)
	if err != nil {
		return nil, err
	}
	return r.Recordings, nil
}

func (c *Client) MediaRecordingStream(ctx context.Context, device string) (<-chan MediaRecordingEvent, func(), error) {
	if device == "" {
		return nil, nil, fmt.Errorf("device is required")
	}
	path := "/services/media/recordings/stream?device=" + device
	req, err := http.NewRequestWithContext(ctx, "GET", c.url(path), nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "text/event-stream")
	resp, err := c.transport.do(req)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode != 200 {
		resp.Body.Close()
		return nil, nil, fmt.Errorf("recordings stream: %s", resp.Status)
	}

	ch := make(chan MediaRecordingEvent, 64)
	done := make(chan struct{})
	cancel := func() {
		close(done)
		resp.Body.Close()
	}

	go func() {
		defer close(ch)
		buf := make([]byte, 0, 4096)
		tmp := make([]byte, 1024)
		for {
			n, err := resp.Body.Read(tmp)
			if n > 0 {
				buf = append(buf, tmp[:n]...)
				for {
					idx := strings.Index(string(buf), "\n\n")
					if idx < 0 {
						break
					}
					block := string(buf[:idx])
					buf = buf[idx+2:]
					var evtName, evtData string
					for _, line := range strings.Split(block, "\n") {
						if strings.HasPrefix(line, "event: ") {
							evtName = strings.TrimPrefix(line, "event: ")
						} else if strings.HasPrefix(line, "data: ") {
							evtData = strings.TrimPrefix(line, "data: ")
						}
					}
					if evtData == "" {
						continue
					}
					var rec MediaRecording
					if json.Unmarshal([]byte(evtData), &rec) != nil {
						continue
					}
					select {
					case ch <- MediaRecordingEvent{Event: evtName, Data: rec}:
					case <-done:
						return
					}
				}
			}
			if err != nil {
				return
			}
		}
	}()

	return ch, cancel, nil
}
