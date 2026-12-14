package loom

import "fmt"

// Type endpoint response helpers

func (ep Endpoint[TIn, TOut]) Response(code int, result TOut, err error) Response[TOut] {
	return Response[TOut]{
		Code:   code,
		result: result,
		err:    err,
	}
}

func (ep Endpoint[TIn, TOut]) Ok(t TOut) Response[TOut] {
	return Ok(t)
}

func (ep Endpoint[TIn, TOut]) OkZ() Response[TOut] {
	var zT TOut
	return ep.Ok(zT)
}

func (ep Endpoint[TIn, TOut]) RedirectTemp(dest string) Response[TOut] {
	return RedirectTemp[TOut](dest)
}

func (ep Endpoint[TIn, TOut]) RedirectPerm(dest string) Response[TOut] {
	return RedirectPerm[TOut](dest)
}

// Errors

func (ep Endpoint[TIn, TOut]) ISE(err error) Response[TOut] {
	return ISE[TOut](err)
}

func (ep Endpoint[TIn, TOut]) ISEf(msg string, args ...any) Response[TOut] {
	return ISE[TOut](fmt.Errorf(msg, args...))
}

func (ep Endpoint[TIn, TOut]) NotFound(msg string) Response[TOut] {
	return NotFound[TOut](msg)
}

func (ep Endpoint[TIn, TOut]) NotFoundf(format string, args ...any) Response[TOut] {
	return NotFoundf[TOut](format, args...)
}

func (ep Endpoint[TIn, TOut]) BadReq(msg string) Response[TOut] {
	return BadReq[TOut](msg)
}

func (ep Endpoint[TIn, TOut]) BadReqf(format string, args ...any) Response[TOut] {
	return BadReqf[TOut](format, args...)
}

func (ep Endpoint[TIn, TOut]) Unauthorized(err error) Response[TOut] {
	return Unauthorizedf[TOut]("%s", err.Error())
}

func (ep Endpoint[TIn, TOut]) Unauthorizedf(format string, args ...any) Response[TOut] {
	return Unauthorizedf[TOut](format, args...)
}

func (ep Endpoint[TIn, TOut]) Forbiddenf(format string, args ...any) Response[TOut] {
	return Forbiddenf[TOut](format, args...)
}

func (ep Endpoint[TIn, TOut]) Unimplemented() Response[TOut] {
	return Unimplemented[TOut]()
}
