package loom

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/jdotrjs/nonstdlib/must"
	"github.com/jdotrjs/nonstdlib/nscontext"
)

var (
	ErrNotImplemented = errors.New("Not implemented")
)

type AnyResponse interface {
	Status() int
	Result() any
	Err() error
}

/*
TODO[loom-feat]: WIP: replace the existing response klude

type Response2[T any] struct {
	tml      *TemplatedResponse[T]
	value    *ValuedResponse[T]
	redirect *RedirectResponse
	stream   *StreamResponse[T]
}

type TemplatedResponse[T any] struct {
	tmpl *template.Template
	data T
}

type ValuedResponse[T any] struct {
	Status int
}

type RedirectResponse struct {
	Status int
	dest   string
}

type StreamResponse[T any] struct {
}
*/

// Response describes the output of a loom Endpoint. It contains enough
// information to render the response to the client and allows header
// manipulation, redirection, and SSE streaming through
type Response[T any] struct {
	// http status Code that will be sent for this response
	Code int

	// headers that will be set on the outgoing request
	header http.Header

	// result that will get packaged into the payload; by convention this
	// will likely be nil for error cases *but* in mixed/incomplete failure
	// modes it may be set. Will always be written if present.
	//
	// TODO: clean this up -- stored as any instead of T because we nil-check later
	// alternatively maybe don't? all constructors take a T so it remains
	// (relatively) typesafe despite any
	result any

	// An error that will be used to extract an error message; by convention
	// this is not set for success but will always be rendered if present
	err error

	// Cookies contains cookis that will be set when sending the request; the name
	// used in the map will preempt the name on the cookie itself if they differ
	Cookies map[string]*http.Cookie

	// if the response is a redirect this will be set and short circuit response
	// encoding to use http.Redirect
	redirectTarget string
	streamFn       func(ctx context.Context, rw http.ResponseWriter) error
}

var _ AnyResponse = &Response[any]{}

func NewResponse[T any](code int, result T) Response[T] {
	return Response[T]{Code: code, result: result}
}
func NewErrResponse[T any](code int, err error) Response[T] { return Response[T]{Code: code, err: err} }

func (r Response[T]) Status() int         { return r.Code }
func (r Response[T]) Result() any         { return r.result }
func (r Response[T]) Err() error          { return r.err }
func (r Response[T]) Header() http.Header { return r.header }
func (r Response[T]) IsRedirect() bool {
	return (r.Code == http.StatusPermanentRedirect || r.Code == http.StatusTemporaryRedirect) && r.redirectTarget != ""
}
func (r Response[T]) IsStream() bool { return r.streamFn != nil }
func (r Response[T]) StartStream(ctx context.Context, rw http.ResponseWriter) (bool, error) {
	if !r.IsStream() {
		return false, nil
	}
	return true, r.streamFn(ctx, rw)
}

func (r *Response[T]) SetResult(v T) {
	r.result = v
}

func (r *Response[T]) GetResult() (T, bool) {
	t, ok := r.result.(T)
	return t, ok
}

func (r *Response[T]) IsErr() bool {
	return r.err != nil
}

func (r *Response[T]) GetError() error {
	return r.err
}

// renders the standard API response JSON:
//
//	{
//	  "success":   boolean
//	  "error_msg": string
//	  "result":    any
//	}
//
// returns an error if JSON encoding fails.
//
// The error_msg content is derived from the collection of user errors available
// in the error tree of Response.err. When multiple UserErrors are present their
// error strings are concatenated with \n separator.
func (r Response[T]) Render(ctx context.Context) ([]byte, error) {
	log := nscontext.GetLogger(ctx)

	content := map[string]any{}
	content["success"] = r.err == nil

	// context.Canceled indicates the user hung up and
	// (1) won't receive the response
	// (2) we don't need to log it
	if r.err != nil && !errors.Is(r.err, context.Canceled) {
		errMsg := ""
		// TODO[loom:error-handling]: ctxExposeErrors made sense when we had a
		// dedicated user error that could be extracted. Potentially it doesn't
		// make sense now
		if expose, _ := ctxExposeErrors.Get(ctx); expose {
			errMsg = r.err.Error()
		} else {
			errMsg = r.defaultErrMsg()
		}
		if initCompleted {
			log.Error("API request error", "status", r.Status(), "err", r.err, "user_visible_msg", errMsg)
		}

		if r.Code >= 500 {
			// TODO[loom:o11y]: is this error captured elsewhere pre-render
			// sentry.CaptureError(ctx, r.err, map[string]string{
			// 	"status_code": strconv.Itoa(r.Code),
			// })
		}
		content["error_msg"] = errMsg
		if requestId, ok := ctxRequestId.Get(ctx); ok {
			content["error_id"] = requestId
		}
	}

	if r.result != nil {
		content["result"] = r.result
	}
	return json.Marshal(content)
}

func (r Response[T]) defaultErrMsg() string {
	st := r.Status()
	switch {
	case st == 401 || st == 403:
		return "Access not allowed"
	case st == 404:
		return "Requested resource not found"
	case st >= 400 && st < 500:
		return "Bad request"
	case st >= 500:
		return "Internal server error"
	}
	return "Unknown error handling request."
}

// WriteNativeResponse constructs Response-compatible JSON output when we need to
// operate in the context of a go-native http.Handler/Func. Will be rendered as
// a success if payload is set and failure if err is not nil.
//
// err takes precedence and only err *or* payload will be returned. The error_msg
// is sourced from err.Error()
func WriteNativeResponse(ctx context.Context, w http.ResponseWriter, statusCode int, payload any, err error) {
	var resp Response[any]
	if err != nil {
		resp = NewErrResponse[any](statusCode, err)
	} else {
		resp = NewResponse(statusCode, payload)
	}

	log := nscontext.GetLogger(ctx)
	bs, err := resp.Render(ctx)
	if err != nil {
		log.Warn("Failed to render response JSON", "err", err)
		http.Error(w, string(genericErrJSON), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_, err = w.Write(bs)
	if err != nil {
		log.Error("failed writing response", "err", err)
	}
}

func WriteNativeErrResponse(ctx context.Context, w http.ResponseWriter, statusCode int, err error) {
	if err == nil {
		err = errors.New("Request failed")
	}
	WriteNativeResponse(ctx, w, statusCode, nil, err)
}

var genericErrJSON []byte
var initCompleted bool = false

var jsonOnce sync.Once

func init() {
	jsonOnce.Do(func() {
		genericErrJSON = must.Must(ISE[any](errors.New("Failed handling request.")).Render(context.Background()))
	})
	initCompleted = true
}
