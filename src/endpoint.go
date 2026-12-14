package loom

import (
	"context"
	"net/http"
)

// EndpointHandlerFn
type EndpointHandlerFn[TIn any, TOut any] func(context.Context, TIn) Response[TOut]

// Endpoint is a typed HTTP handler that defines a *http.Request -> TIn pipeline
// and a function that operates on the constructed TIn
type Endpoint[TIn any, TOut any] struct {
	// InputBuilder maps an incoming Request[TIn] into handler args: ctx and TIn.
	// see loom_input.go for details.
	InputBuilder InputFactory[TIn]

	// Handler is called with the constructed ctx and TIn. It returns a Response[TOut]
	// intended for the client.
	Handler EndpointHandlerFn[TIn, TOut]
}

type EndpointAny = Endpoint[any, any]

type NoBodyArg struct{}

func NewEndpoint[TIn any, TOut any](
	inputBuilder InputFactory[TIn],
	handler EndpointHandlerFn[TIn, TOut],
) Endpoint[TIn, TOut] {
	return Endpoint[TIn, TOut]{
		InputBuilder: inputBuilder,
		Handler:      handler,
	}
}

func (ep Endpoint[TIn, TOut]) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	doRequest(ep.Handler, ep.InputBuilder, rw, req)
}
