package manza

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Reconnect backoff for WebhookListenersService.Stream: it doubles from
// streamBackoffInitial up to streamBackoffMax, and resets after a connection
// delivered a webhook or stayed up for streamBackoffMax.
var (
	streamBackoffInitial = 500 * time.Millisecond
	streamBackoffMax     = 10 * time.Second
)

// WebhookListenersService opens and closes listen sessions and reads their
// event stream: a copy of every subscribed webhook (and, with Authorizer,
// every transfer-authorization challenge) delivered to a local tool such as
// `manza listen`. The server sends bodies unsigned; sign each one at forward
// time with the session's SigningSecret (WebhookHeaders). Every call needs
// the ScopeWebhookListenersWrite scope. Beta: the API may change this
// surface in a minor release.
type WebhookListenersService struct{ client *Client }

// ScopeWebhookListenersWrite is the API key scope every listen call needs.
const ScopeWebhookListenersWrite = "webhook_listeners:write"

// WebhookListenerParams is the body of POST /api/webhook_listeners. No
// Events means every subscribable event. Authorizer also mirrors each
// payment.authorization_requested challenge, and needs transfers:authorize
// on the same key.
type WebhookListenerParams struct {
	Events     []string `json:"events"`
	Authorizer bool     `json:"authorizer"`
}

// Create calls POST /api/webhook_listeners. Decode the response onto a
// WebhookListener and pass it to Stream.
func (s *WebhookListenersService) Create(ctx context.Context, params WebhookListenerParams) (*Response, error) {
	if params.Events == nil {
		params.Events = []string{}
	}
	return s.client.post(ctx, "api/webhook_listeners", params)
}

// Delete calls DELETE /api/webhook_listeners/:id, closing the session.
func (s *WebhookListenersService) Delete(ctx context.Context, id string) (*Response, error) {
	return s.client.delete(ctx, encodePath("api/webhook_listeners", id))
}

// WebhookListenerStreamOptions configures Stream. LastEventID resumes after
// a ListenerEvent.StreamID seen earlier (the server keeps about 5 minutes).
type WebhookListenerStreamOptions struct {
	LastEventID string
}

// Stream reads the listener's server-sent event stream and yields one
// ListenerEvent per webhook frame:
//
//	for event, err := range client.WebhookListeners.Stream(ctx, listener, manza.WebhookListenerStreamOptions{}) {
//		if err != nil {
//			return err // the stream has ended
//		}
//		header := manza.WebhookHeaders(listener.SigningSecret, event.EventType, event.EventID, event.ID, event.Body, time.Now())
//		// POST event.Body with header to the local server
//	}
//
// A dropped connection is reopened with Last-Event-ID, backing off from
// 500ms to 10s (at least a 429's Retry-After in seconds), so no frame the
// server still keeps (about 5 minutes) is lost or repeated. The backoff
// resets only after a connection delivered a webhook or stayed up for 10s. The stream ends on a
// listener_closed frame, when ctx is done (without an error), or with one
// yielded error:
//   - *Error for a 3xx (redirects are not followed) or a 4xx other than
//     429; the API refuses every connect with a 403 (KindForbidden), a
//     reconnect to an expired or closed session included, so create a new
//     one;
//   - the first connect failing in any way, before any stream opened;
//   - a 2xx that is not text/event-stream;
//   - *ArgumentError when listener.StreamURL is empty, has no path or has a
//     query that is not URL-encoded;
//   - a webhook frame whose data is not JSON carrying a non-empty id,
//     event_type, event_id and body.
//
// The stream is always read on the client's base URL: only StreamURL's path
// and query are kept, so the API key never leaves the API host (staging
// answers StreamURL on a legacy host, the same app). A 429, a 5xx or a
// transport error after the stream first opened is retried.
func (s *WebhookListenersService) Stream(ctx context.Context, listener WebhookListener, opts WebhookListenerStreamOptions) iter.Seq2[ListenerEvent, error] {
	return func(yield func(ListenerEvent, error) bool) {
		target, err := s.client.streamTarget(listener.StreamURL)
		if err != nil {
			yield(ListenerEvent{}, err)
			return
		}

		lastID := opts.LastEventID
		backoff := streamBackoffInitial
		opened := false
		for {
			resp, err := s.client.openStream(ctx, target, lastID)
			if ctx.Err() != nil {
				if resp != nil {
					resp.Body.Close()
				}
				return
			}
			wait := backoff
			if err != nil {
				if !opened || !retryableStreamError(err) {
					yield(ListenerEvent{}, err)
					return
				}
				var apiErr *Error
				if errors.As(err, &apiErr) && apiErr.RetryAfter > 0 {
					wait = max(wait, time.Duration(apiErr.RetryAfter)*time.Second)
				}
			} else {
				opened = true
				connectedAt := time.Now()
				stop, delivered := readStream(resp, &lastID, yield)
				if stop || ctx.Err() != nil {
					return
				}
				// Only a healthy connection resets the backoff: one that
				// opens (even with a control frame) and drops at once is
				// retried more slowly each time.
				if delivered || time.Since(connectedAt) >= streamBackoffMax {
					backoff, wait = streamBackoffInitial, streamBackoffInitial
				}
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			backoff = min(backoff*2, streamBackoffMax)
		}
	}
}

// readStream reads one opened connection, closing its body however the
// read ends (a panic in the caller's loop included).
func readStream(resp *http.Response, lastID *string, yield func(ListenerEvent, error) bool) (stop, delivered bool) {
	defer resp.Body.Close()
	return readListenerFrames(bufio.NewReader(resp.Body), lastID, yield)
}

// streamTarget is the stream_url's escaped path and query on the base URL.
// An absolute stream_url's own scheme, userinfo, host, port and fragment are
// dropped, so the API key is never sent off the API host.
func (c *Client) streamTarget(streamURL string) (string, error) {
	if streamURL == "" {
		return "", &ArgumentError{Message: "webhook listener has no stream_url"}
	}
	ref, err := url.Parse(streamURL)
	if err != nil {
		return "", &ArgumentError{Message: "webhook listener stream_url is not a URL"}
	}
	path := strings.TrimLeft(ref.EscapedPath(), "/")
	if path == "" {
		return "", &ArgumentError{Message: "webhook listener stream_url has no path"}
	}
	if !validRawQuery(ref.RawQuery) {
		return "", &ArgumentError{Message: "webhook listener stream_url has a query that is not URL-encoded"}
	}
	target := c.baseURL + "/" + path
	if ref.RawQuery != "" {
		target += "?" + ref.RawQuery
	}
	return target, nil
}

// validRawQuery reports whether q holds only characters a URL query may
// carry unencoded, and well-formed percent escapes: url.Parse keeps a space,
// a "<" or a "%ZZ" as given, which would put a malformed request on the wire.
func validRawQuery(q string) bool {
	for i := 0; i < len(q); i++ {
		c := q[i]
		if c == '%' {
			if i+2 >= len(q) || !isHex(q[i+1]) || !isHex(q[i+2]) {
				return false
			}
			i += 2
			continue
		}
		if c <= ' ' || c >= 0x7f || strings.IndexByte("\"<>\\^`{|}", c) >= 0 {
			return false
		}
	}
	return true
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

func retryableStreamError(err error) bool {
	var connErr *ConnectionError
	if errors.As(err, &connErr) {
		return true
	}
	var apiErr *Error
	return errors.As(err, &apiErr) && (apiErr.Kind == KindRateLimit || apiErr.Kind == KindServer)
}

// listenerFrame is the data of a webhook frame. Body is the JSON string of
// the exact bytes to forward.
type listenerFrame struct {
	ID        string  `json:"id"`
	EventType string  `json:"event_type"`
	EventID   string  `json:"event_id"`
	Body      *string `json:"body"`
}

// readListenerFrames parses server-sent events from r and yields each
// webhook frame. *lastID advances only once a frame is complete, so a drop
// mid-frame re-delivers it. It reports true when the stream must end (the
// listener closed, the caller stopped, or a malformed frame was yielded)
// and false when the connection dropped and should be reopened. delivered
// reports whether a webhook was yielded.
func readListenerFrames(r *bufio.Reader, lastID *string, yield func(ListenerEvent, error) bool) (stop, delivered bool) {
	var event, id string
	var data []string
	hasID := false
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return false, delivered // a partial line is dropped with its frame
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")

		if line != "" {
			if strings.HasPrefix(line, ":") {
				continue // a comment: heartbeat
			}
			field, value, _ := strings.Cut(line, ":")
			value = strings.TrimPrefix(value, " ")
			switch field {
			case "event":
				event = value
			case "data":
				data = append(data, value)
			case "id":
				if !strings.ContainsRune(value, 0) {
					id, hasID = value, true
				}
			}
			continue
		}

		// A blank line dispatches the frame. Without its own id line it
		// carries the last one (the SSE last-event-ID rule).
		streamID := *lastID
		if hasID {
			streamID = id
		}
		switch event {
		case "webhook":
			frame, err := parseWebhookFrame(data)
			if err != nil {
				yield(ListenerEvent{}, fmt.Errorf("manza: malformed webhook frame %q: %w", streamID, err))
				return true, delivered
			}
			delivered = true
			if !yield(ListenerEvent{ID: frame.ID, EventType: frame.EventType, EventID: frame.EventID, Body: []byte(*frame.Body), StreamID: streamID}, nil) {
				return true, delivered
			}
		case "listener_closed":
			return true, delivered
		}
		// Anything else (pgbus:* control frames, unnamed events) is skipped.
		*lastID = streamID
		event, data, hasID = "", nil, false
	}
}

// parseWebhookFrame decodes a webhook frame's data, which must carry every
// field: a frame without a body would be forwarded as an empty POST.
func parseWebhookFrame(data []string) (listenerFrame, error) {
	var frame listenerFrame
	if err := json.Unmarshal([]byte(strings.Join(data, "\n")), &frame); err != nil {
		return frame, err
	}
	if frame.ID == "" || frame.EventType == "" || frame.EventID == "" || frame.Body == nil || *frame.Body == "" {
		return frame, errors.New("missing id, event_type, event_id or body")
	}
	return frame, nil
}
