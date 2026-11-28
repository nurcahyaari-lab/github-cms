// Package response writes JSON responses in one shape for every handler:
// {"message": "...", "data": ..., "error": "..."}.
package response

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

const maxBody = 5 << 20

type Response[T any] struct {
	Message string `json:"message,omitempty"`
	Data    *T     `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

type options[T any] struct {
	httpCode int
	message  string
	data     *T
}

type Option[T any] func(o *options[T])

func SetHttpCode[T any](code int) Option[T] {
	return func(o *options[T]) { o.httpCode = code }
}

func SetMessage[T any](message string) Option[T] {
	return func(o *options[T]) { o.message = message }
}

func SetData[T any](data T) Option[T] {
	return func(o *options[T]) { o.data = &data }
}

// Json writes a success response. The status is 200 unless SetHttpCode says otherwise.
func Json[T any](w http.ResponseWriter, opts ...Option[T]) {
	o := options[T]{httpCode: http.StatusOK}
	for _, opt := range opts {
		opt(&o)
	}
	write(w, o.httpCode, Response[T]{Message: o.message, Data: o.data})
}

// Error writes {"error": "..."}. Server errors (5xx) are also logged.
func Error(w http.ResponseWriter, status int, err error) {
	if status >= http.StatusInternalServerError {
		log.Printf("http: request failed: %v", err)
	}
	write(w, status, Response[struct{}]{Error: err.Error()})
}

// ReadJSON reads the request body into v.
func ReadJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, maxBody)).Decode(v)
}

func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
