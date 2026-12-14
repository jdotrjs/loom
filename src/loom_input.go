package loom

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bytedance/go-tagexpr/v2/binding"

	"github.com/jdotrjs/loom/telemetry/tracing"
	"github.com/jdotrjs/nonstdlib/iface"
	"github.com/jdotrjs/nonstdlib/nscontext"
)

// InputFactory constructs an endpoint-specific input arg from the http.Request.
// It optionally returns a new context that will be used for the request in the
// event we need to attach any attributes for metrics/traces.
//
// If there are errors constructing the arg returning a non-nil response will
// terminate the request with that response as the content sent back to the client.
//
// Because this doesn't lend itself to composition prefer InputBuilder when
// possible.
type InputFactory[TIn any] func(Request[TIn]) (context.Context, TIn, AnyResponse)

// InputBuilder is basically an InputFactory but that can act additively on a previously
// construct Endpoint arg (the provided TIn).
type InputBuilder[TIn any] func(TIn, Request[TIn]) (context.Context, TIn, AnyResponse)

// Assemble combines a series of InputBuilders into a single factory for use in
// an Endpoint. Builders are called in order and any builder that returns a non-nil
// AnyResponse will terminate the chain with a zero-value TIn and the returned
// response.
func Assemble[TIn any](assemblyLine ...InputBuilder[TIn]) InputFactory[TIn] {
	return func(r Request[TIn]) (context.Context, TIn, AnyResponse) {
		var zT TIn
		var acc TIn
		var newCtx context.Context
		var errResp AnyResponse
		for _, builder := range assemblyLine {
			newCtx, acc, errResp = builder(acc, r)
			if !iface.IsNil(errResp) {
				return newCtx, zT, errResp
			}
		}
		return newCtx, acc, nil
	}
}

var defaultBinder = binding.Default()

// DefaultBinder takes an initial argument state (`start`) and a request
// then maps values from the Request into `start` based on struct tags.
// This meets the InputBuilder type so a common pattern is:
//
//	endpoint.InputBuilder = Assemble(DefaultBinder[RequsetArgType])
//
// A new context and the populated argument are returned.
// On error a bad request AnyResponse is returned
func DefaultBinder[T any](start T, req Request[T]) (context.Context, T, AnyResponse) {
	ctx, span := tracing.Start(req.Context(), "GenericBinder")
	defer span.End()

	err := defaultBinder.BindAndValidate(&start, req.Request, req.PathParams())
	if err != nil {
		span.RecordError(err)
		nscontext.GetLogger(ctx).Error("failed to build request", "error", err)
		return req.Context(), start, BadReq[any]("request was invalid")
	}
	return req.Context(), start, nil
}

// Does not parse the body: the default binder unmarshals application/json into
// the struct before raw_body runs, failing payloads before any signature check.
var rawBodyBinder = func() *binding.Binding {
	b := binding.New(nil)
	b.ResetJSONUnmarshaler(func([]byte, any) error { return nil })
	return b
}()

// RawBodyBinder extracts non-body attributes into the arg struct and binds the body to
// a `raw_body:""` tagged field of type []byte.
// In the case of a read failure the binder will set the raw_body field to empty so
// the handler should handle that as a failure case.
func RawBodyBinder[T any](start T, req Request[T]) (context.Context, T, AnyResponse) {
	ctx, span := tracing.Start(req.Context(), "RawBodyBinder")
	defer span.End()

	if err := rawBodyBinder.BindAndValidate(&start, req.Request, req.PathParams()); err != nil {
		span.RecordError(err)
		nscontext.GetLogger(ctx).Error("failed to build request", "error", err)
		return req.Context(), start, BadReq[any]("request was invalid")
	}
	return req.Context(), start, nil
}

// MaxBodyBytes checks the declared Content-Length before any binder reads the body.
// A caller that omits or understates it still needs an outer http.MaxBytesHandler for
// enforcement.
func MaxBodyBytes[T any](max int64) InputBuilder[T] {
	return func(start T, req Request[T]) (context.Context, T, AnyResponse) {
		if req.ContentLength > max {
			return req.Context(), start, NewErrResponse[any](
				http.StatusRequestEntityTooLarge,
				// TODO[loom:errors]: This is an example of when we might want
				// to provide a user-level error. An alternative would be to
				// define a fixed set of errors that loom internals might
				// return and let users configure err->message mappings
				fmt.Errorf("body exceeds %d bytes", max),
			)
		}
		return req.Context(), start, nil
	}
}
