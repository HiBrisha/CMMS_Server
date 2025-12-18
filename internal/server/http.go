package server

import (
	"net/http"
)

func StartHTTPServer(handler http.Handler, port string) error {
	return http.ListenAndServe(":"+port, handler)
}
