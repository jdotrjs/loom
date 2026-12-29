package loom

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/jdotrjs/nonstdlib/nsjson"
	"github.com/jdotrjs/nonstdlib/set"
)

type CorsConfig struct {
	AllowedHosts     set.Set[string]
	AllowedMethods   set.Set[string]
	AllowedHeaders   set.Set[string]
	AllowCredentials bool
	RejectFunc       http.Handler
}

func BasicCors(cfg CorsConfig) http.Handler {
	matchAny := cfg.AllowedHosts.Has("*")
	allowedMethods := strings.Join(cfg.AllowedMethods.Values(), ",")
	allowedHeaders := strings.Join(cfg.AllowedHeaders.Values(), ",")
	return http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		hdr := rw.Header()
		fmt.Println(nsjson.MustPrettyRender(hdr))
		fromOrigin := strings.ToLower(req.Header.Get("Origin"))
		if matchAny || cfg.AllowedHosts.Has(fromOrigin) {
			hdr.Add("Access-Control-Allow-Origin", fromOrigin)
		} else {
			if cfg.RejectFunc != nil {
				cfg.RejectFunc.ServeHTTP(rw, req)
			} else {
				rw.WriteHeader(http.StatusForbidden)
			}
		}

		hdr.Add("Access-Control-Allow-Methods", allowedMethods)
		hdr.Add("Access-Control-Allow-Headers", allowedHeaders)
		if cfg.AllowCredentials {
			hdr.Add("Access-Control-Allow-Credentials", "true")
		}
		rw.WriteHeader(http.StatusOK)
	})
}
