package loom

import (
	"errors"
	"fmt"
	"net/http"

	pkgerrors "github.com/pkg/errors"
)

// Response creation convience helpers

func Ok[T any](result T) Response[T] {
	return Response[T]{
		Code:   http.StatusOK,
		result: result,
		err:    nil,
	}
}

func OkZ[TOut any]() Response[TOut] {
	var zT TOut
	return Ok(zT)
}

func RedirectTemp[T any](url string) Response[T] {
	return Response[T]{
		Code:           http.StatusTemporaryRedirect,
		redirectTarget: url,
	}
}

func RedirectPerm[T any](url string) Response[T] {
	return Response[T]{
		Code:           http.StatusPermanentRedirect,
		redirectTarget: url,
	}
}

// Common error responses

func ISE[T any](err error) Response[T] {
	return Response[T]{
		Code:   http.StatusInternalServerError,
		result: nil,
		err:    pkgerrors.WithStack(err),
	}
}

func NotFoundf[T any](format string, args ...any) Response[T] {
	return NotFound[T](fmt.Sprintf(format, args...))
}

func NotFound[T any](msg string) Response[T] {
	return Response[T]{
		Code:   http.StatusNotFound,
		result: nil,
		err:    errors.New(msg),
	}
}

func BadReqf[T any](format string, args ...any) Response[T] {
	return BadReq[T](fmt.Sprintf(format, args...))
}

func BadReq[T any](msg string) Response[T] {
	return Response[T]{
		Code:   http.StatusBadRequest,
		result: nil,
		err:    errors.New(msg),
	}
}

func Unauthorizedf[T any](format string, args ...any) Response[T] {
	return Response[T]{
		Code:   http.StatusUnauthorized,
		result: nil,
		err:    fmt.Errorf(format, args...),
	}
}

func Forbiddenf[T any](format string, args ...any) Response[T] {
	return Response[T]{
		Code:   http.StatusForbidden,
		result: nil,
		err:    fmt.Errorf(format, args...),
	}
}

func Unimplemented[T any]() Response[T] {
	return Response[T]{
		Code:   http.StatusNotImplemented,
		result: nil,
		err:    ErrNotImplemented,
	}
}
