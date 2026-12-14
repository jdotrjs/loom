package loom

import (
	"context"
	"net/http"

	"github.com/jdotrjs/nonstdlib/ctxkey"
)

var (
	ctxRequestId    = ctxkey.New[string]("request_id")
	ctxExposeErrors = ctxkey.New[bool]("expose_handler_errs")
	ctxRequestObj   = ctxkey.New[*http.Request]("http_request_obj")
)

func GetRequest(ctx context.Context) *http.Request {
	req, _ := ctxRequestObj.Get(ctx)
	return req
}
