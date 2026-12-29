package loom

import (
	"github.com/jdotrjs/loom/middleware"
)

func NewStack(layers ...middleware.Middleware) *middleware.Stack {
	st := &middleware.Stack{}
	st.Use(layers...)
	return st
}
