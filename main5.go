package main

import "net/http"

type responseWriters struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriters) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
