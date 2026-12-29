package loom

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/jdotrjs/loom/telemetry"
	"github.com/jdotrjs/nonstdlib/iface"
	"github.com/jdotrjs/nonstdlib/nscontext"
)

// doRequest resolves a request given the go http.HandlerFunc args + our arg
// builder & typesafe handler
//
// TODO[loom:cleanup]: this is mostly the original work impl; need to revisit
// and consider how we handle non-API responses (templates, redirects, etc). The
// current solution *works* but there is certainly a cleaner approach.
//
// TODO[loom:telemetry]: I'm relatively certain we need to trace the span
// plumbing through the whole requset handling chain paying particular attention
// to input builders & middleware so that we don't nest things that should be
// sequential. Noodled on this and the lying machine suggests trace.ContextWithSpan
// Also see notes in handler section of this function.
func doRequest[TIn any, TOut any](
	handler func(context.Context, TIn) Response[TOut],
	argBuilder InputFactory[TIn],
	w http.ResponseWriter,
	req *http.Request,
) {
	beginTime := time.Now()

	var endpointArg TIn
	var buldErrResp AnyResponse
	var newCtx context.Context
	var resp Response[TOut]

	defer func() {
		if recovered := recover(); recovered != nil {
			// TODO[loom:feat]: allow configuration af a ponic handler
			// TODO[loom:telemetry]: we should annotate trace data with recover info as well
			panicCounter, err := otel.Meter("").Int64Counter("api_panic")
			if err == nil {
				attrs := []attribute.KeyValue{attribute.String("pattern", req.Pattern)}
				panicCounter.Add(context.Background(), 1, metric.WithAttributes(attrs...))
			}
			w.WriteHeader(http.StatusInternalServerError)
			w.Write(genericErrJSON)
			nscontext.GetLogger(req.Context()).Error("Endpoint panic",
				"endpoint", req.URL.String(),
				"panic", fmt.Sprintf("%v", recovered),
				"panic_type", fmt.Sprintf("%T", recovered),
			)
			panic(recovered)
		}
	}()

	if argBuilder != nil {
		newCtx, endpointArg, buldErrResp = argBuilder(Request[TIn]{Request: req})
		if newCtx != nil {
			req = req.WithContext(newCtx)
		}
	}
	logger := nscontext.GetLogger(req.Context())

	if !iface.IsNil(buldErrResp) {
		// TODO[loom:feat]: we should allow plumbing a handler for the untyped
		// error possibly as a configuration on the endpoint itself

		// this lifts an untyped error response during arg conversion into the
		// typed output. It's true|safe in that we don't make any promises around
		// the error type contents
		resp = Response[TOut]{
			Code:   buldErrResp.Status(),
			result: buldErrResp.Result(),
			err:    buldErrResp.Err(),
		}
	} else {
		resp = handler(
			ctxRequestObj.Set(req.Context(), req),
			endpointArg)

		// TODO[loom:telemetry]: the following seems to group way too many things under
		// the handler context? Unclear if this is a general problem or related
		// to endpoints with background tasks speceficially due to context reuse from the
		// spawning request
		//
		// handlerCtx := ctxkey.RequestObj.Set(req.Context(), req)
		// handlerCtx, span, unwind := tracing.StartUnwindable(handlerCtx, "handler")
		// resp = handler(handlerCtx, endpointArg)
		// span.RecordError(resp.GetError())
		// span.SetInt("resp_code", resp.Code)
		// span.SetBool("is_stream", resp.IsStream())
		// span.SetBool("is_redirect", resp.IsRedirect())
		// span.End()
		// ctx, _ := unwind()
		// req = req.WithContext(ctx)
	}
	defer recordRequest(beginTime, req.Context(), resp)

	for cName, c := range resp.Cookies {
		c.Name = cName
		http.SetCookie(w, c)
	}

	if resp.IsRedirect() {
		http.Redirect(w, req, resp.redirectTarget, resp.Code)
		return
	}

	// TODO[loom:cleanup]: better handling of StartStream error responses
	if streamStarted, err := resp.StartStream(req.Context(), w); streamStarted {
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.Error("failure during stream", "error", err)
			w.Write(genericErrJSON)
		}
		return
	}

	// Assume that all other responses are application/json
	w.Header().Set("Content-Type", "application/json")

	// TODO[loom:feat]: Need to loosen the structure of the response. Probably introduce
	// an interface { Render(context.Context) ([]byte, error) } or similar and a bevy of
	// implementations such that we can trivially support API-style responses, static
	// files, templates, etc.
	respBs, renderErr := resp.Render(req.Context())
	if renderErr != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(genericErrJSON)
		return
	}

	w.WriteHeader(resp.Code)
	_, writeErr := w.Write(respBs)
	if writeErr != nil {
		logger.Error("failed sending response", "url", *req.URL, "error", writeErr)
	}
}

func recordRequest[TOut any](
	beginTime time.Time,
	ctx context.Context,
	resp Response[TOut],
) {
	logger := nscontext.GetLogger(ctx)

	xxBucket := ""
	code := resp.Status()
	switch {
	case code == 0:
		xxBucket = "000" // this constitutes an error condition
	case code < 200:
		xxBucket = "1xx"
	case code < 300:
		xxBucket = "2xx"
	case code < 400:
		xxBucket = "3xx"
	case code < 500:
		xxBucket = "4xx"
	case code >= 500:
		xxBucket = "5xx"
	}
	withAttrs := metric.WithAttributes(
		append(
			[]attribute.KeyValue{attribute.String("resp_bucket", xxBucket)},
			telemetry.GetCtxAttrs(ctx)...)...)

	ctx = context.WithoutCancel(ctx) // we want to record even if there are timeouts
	reqDuration := time.Since(beginTime)

	h, err := telemetry.DurationHistoMsec("api_duration")
	if err == nil {
		h.Record(
			ctx,
			reqDuration.Milliseconds(),
			withAttrs)
	} else {
		logger.Warn("Failed to get duration histo", "err", err)
	}

	rawCount, err := otel.Meter("").Int64Counter("api_count")
	if err == nil {
		rawCount.Add(ctx, 1, withAttrs)
	}
}
