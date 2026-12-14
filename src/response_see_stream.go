package loom

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jdotrjs/nonstdlib/nscontext"
)

const (
	// How often the stall watchdog samples for an in-flight stream write, and
	// how long one must be outstanding before it's worth a log line. The
	// threshold sits above the 15s heartbeat so a healthy stream never trips it.
	streamStallCheckInterval = 15 * time.Second
	streamStallThreshold     = 20 * time.Second
)

// writeSSEData writes one `data: <json>\n\n` SSE frame, returning the bytes
// written and the first error. Split out so callers can account for both —
// net/http's ResponseWriter reports short writes only via the error, which the
// previous inline version dropped on the floor.
func writeSSEData(rw http.ResponseWriter, data []byte) (int, error) {
	total := 0
	for _, chunk := range [][]byte{[]byte("data: "), data, []byte("\n\n")} {
		n, err := rw.Write(chunk)
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// StreamFn is called when a SSE stream begins. TOut objects queued to then
// emitter channel will be marshalled to JSON and flushed to the client.
// endStream should be called when the stream is completed. Sends a heartbeat
// every 15 seconds to keep the connection active.
//
// if an error is returned gets logged and a generic error is written to the
// connection
type StreamFn[TOut any] func(
	ctx context.Context,
	emitter chan<- TOut,
	endStream func(),
) error

func (ep Endpoint[TIn, TOut]) Stream(doStream StreamFn[TOut]) Response[TOut] {
	streamFn := func(ctx context.Context, rw http.ResponseWriter) error {
		logger := nscontext.GetLogger(ctx)

		rw.Header().Set("Content-Type", "text/event-stream")
		rw.Header().Set("Cache-Control", "no-cache")
		rw.Header().Set("Connection", "keep-alive")
		rw.Header().Set("X-Accel-Buffering", "no")

		emitChan := make(chan TOut)

		flusher, ok := rw.(http.Flusher)
		if !ok {
			ise := ep.ISEf("streaming not supported")
			bs, _ := ise.Render(ctx)
			http.Error(rw, string(bs), ise.Code)
			return ise.err
		}

		// Send the HTTP response headers immediately so the client knows the
		// connection is established, even before any events arrive.
		rw.WriteHeader(http.StatusOK)
		flusher.Flush()

		// Delivery accounting. Until these existed a stream logged exactly two
		// lines, both at teardown ("context canceled" + the request's duration),
		// so a connection that carried every event and one that carried none
		// were indistinguishable in the logs — and rw.Write's error was
		// discarded, hiding outright write failures too. `written`/`bytesOut`
		// are the server's side of the story; the client records its own count
		// (see streamBreadcrumb in ui-adt). A mismatch localises a stall to the
		// network path between them rather than to either end.
		var written, bytesOut atomic.Int64
		// Unix nanos of a write currently in flight, 0 when idle. A write that
		// blocks parks the select loop below — including its heartbeat — so the
		// stream goes silent with no error and no disconnect. Only an outside
		// observer can see that, hence the watchdog goroutine.
		var writeStartedAt atomic.Int64

		streamStart := time.Now()
		logger.Info("stream opened")
		defer func() {
			logger.Info("stream closed",
				"written", written.Load(),
				"bytes", bytesOut.Load(),
				"open_for", time.Since(streamStart).String(),
				"write_in_flight", writeStartedAt.Load() != 0,
			)
		}()

		go func() {
			ticker := time.NewTicker(streamStallCheckInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					startedAt := writeStartedAt.Load()
					if startedAt == 0 {
						continue
					}
					if blocked := time.Since(time.Unix(0, startedAt)); blocked > streamStallThreshold {
						logger.Warn("stream write stalled",
							"blocked_for", blocked.String(),
							"written", written.Load(),
							"bytes", bytesOut.Load(),
						)
					}
				}
			}
		}()

		doEmit := func(event TOut) {
			data, err := json.Marshal(event)
			if err != nil {
				logger.Error("failed marshalling stream event", "err", err, "event", event)
				return
			}
			writeStartedAt.Store(time.Now().UnixNano())
			n, werr := writeSSEData(rw, data)
			flusher.Flush()
			writeStartedAt.Store(0)
			if werr != nil {
				logger.Warn("stream write failed", "err", werr, "written", written.Load())
				return
			}
			written.Add(1)
			bytesOut.Add(int64(n))
		}

		// TODO[loom:cleanup]: I think we leak then doneChan on any case where
		// endStream isnot called
		doneChan := make(chan struct{}, 1)
		endStream := func() {
			doneChan <- struct{}{}
		}
		// TODO[loom:cleanup]: I also think we leak the streamErrChan
		streamErrChan := make(chan error, 1)
		go func() {
			err := doStream(ctx, emitChan, endStream)
			if err != nil {
				streamErrChan <- err
			}
		}()

		// Send SSE comments periodically to keep the connection alive through
		// proxies and load balancers that close idle connections.
		heartbeat := time.NewTicker(15 * time.Second)
		defer heartbeat.Stop()

		for {
			select {
			case t := <-emitChan:
				doEmit(t)
			case <-heartbeat.C:
				// Accounted like a data frame: on an idle stream the heartbeat
				// is the only write, so it's the only thing that can surface a
				// dead or blocked connection.
				writeStartedAt.Store(time.Now().UnixNano())
				_, err := rw.Write([]byte(": heartbeat\n\n"))
				flusher.Flush()
				writeStartedAt.Store(0)
				if err != nil {
					logger.Warn("stream heartbeat write failed", "err", err, "written", written.Load())
				}
			case <-doneChan:
				// stream ended gracefully in handler
				return nil
			case err := <-streamErrChan:
				return err
			case <-ctx.Done():
				if errors.Is(ctx.Err(), context.Canceled) {
					logger.Info("context canceled in streaming handler")
					return nil
				}
				return ctx.Err()
			}
		}
	}

	return Response[TOut]{
		Code:     http.StatusOK,
		streamFn: streamFn,
	}
}
