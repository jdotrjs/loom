package middleware

import (
	"net/http"

	"github.com/jdotrjs/nonstdlib/ctxkey"
	"github.com/jdotrjs/nonstdlib/nsstrings"
)

type Middleware func(next http.Handler) http.Handler
type Stack struct {
	stack []Middleware
}

func (s *Stack) Use(layers ...Middleware) {
	s.stack = append(s.stack, layers...)
}

func (s *Stack) Build(final http.Handler) http.Handler {
	handler := final
	for i := len(s.stack) - 1; i >= 0; i-- {
		handler = s.stack[i](handler)
	}

	return handler
}

var ctxRequestId = ctxkey.New[string]("loom.request_id")

func SetRequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ctx = ctxRequestId.Set(ctx, nsstrings.Random(12))
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func GetRequestId(req *http.Request) string {
	id, _ := ctxRequestId.Get(req.Context())
	return id
}

// type CorsCheck interface {
// 	Allow(http.ResponseWriter, *http.Request) (bool, error)
// }

// func SimpleCors(reject http.Handler, checks ...CorsCheck) http.Handler {
// 	if reject == nil {
// 		reject = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 			w.WriteHeader(http.StatusForbidden)
// 		})
// 	}

// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		for _, ck := range checks {
// 			if ok, err := ck.Allow(w, r); err != nil {
// 				reject.ServeHTTP(w, r)
// 				return
// 			} else if ok {
// 				return
// 			}
// 		}
// 		reject.ServeHTTP(w, r)
// 	})
// }

// type SimpleCorsSpec struct {
// 	AllowedOrigins   set.Set[string]
// 	AllowedMethods   set.Set[string]
// 	AllowedHeaders   set.Set[string]
// 	AllowCredentials bool
// }

// func (scs SimpleCorsSpec) Allow(w http.ResponseWriter, r *http.Request) (bool, error) {

// 	return true, nil
// }

// type CorsCheckFunc func(*http.Request) (bool, error)

// func (ccf CorsCheckFunc) Allow(w http.ResponseWriter, r *http.Request) (bool, error) {
// 	return ccf(req)
// }
