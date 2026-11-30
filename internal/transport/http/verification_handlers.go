package httptransport

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// VerificationResponse is a search engine verification file.
type VerificationResponse struct {
	Name string `json:"name"`
}

// handleListVerifications is GET /api/site/verifications.
func (s *Server) handleListVerifications(w http.ResponseWriter, r *http.Request) {
	names, err := s.Verification.List(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	res := make([]VerificationResponse, len(names))
	for i, n := range names {
		res[i] = VerificationResponse{Name: n}
	}
	response.Json(w, response.SetData(res))
}

// handleUploadVerification is POST /api/site/verifications, a multipart form
// with the verification file in "file". It commits the file to the repo root.
func (s *Server) handleUploadVerification(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, port.MaxVerificationSize+1<<20) // room for the form fields
	file, _, err := r.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			err = errors.New("this is not a Google verification file: it is too big")
		}
		response.Error(w, http.StatusBadRequest, err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, port.MaxVerificationSize+1))
	if err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("read file: %w", err))
		return
	}
	name, err := s.Verification.Upload(r.Context(), data)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetHttpCode[VerificationResponse](http.StatusCreated), response.SetData(VerificationResponse{Name: name}))
}

// handleDeleteVerification is DELETE /api/site/verifications/{name}.
func (s *Server) handleDeleteVerification(w http.ResponseWriter, r *http.Request) {
	if err := s.Verification.Delete(r.Context(), chi.URLParam(r, "name")); err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetMessage[any]("verification file removed"))
}
