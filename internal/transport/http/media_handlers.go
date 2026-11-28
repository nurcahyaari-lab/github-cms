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

// UploadResponse is the answer of POST /api/media.
type UploadResponse struct {
	URL string `json:"url"`
}

// handleUploadMedia is POST /api/media, a multipart form with the image in "file".
// It commits the image to the repo and returns its URL on the blog.
func (s *Server) handleUploadMedia(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, port.MaxUploadSize+1<<20) // room for the form fields
	file, _, err := r.FormFile("file")
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			err = fmt.Errorf("images can be at most %d MB", port.MaxUploadSize>>20)
		}
		response.Error(w, http.StatusBadRequest, err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, port.MaxUploadSize+1))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}
	url, err := s.MediaService.Upload(r.Context(), data)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetHttpCode[UploadResponse](http.StatusCreated), response.SetData(UploadResponse{URL: url}))
}

// handleGetUpload is GET /uploads/*. It serves uploaded images from the repo, so
// they show in the editor before GitHub Pages has deployed them.
func (s *Server) handleGetUpload(w http.ResponseWriter, r *http.Request) {
	data, err := s.MediaService.File(r.Context(), port.UploadsDir+"/"+chi.URLParam(r, "*"))
	if err != nil {
		http.Error(w, http.StatusText(errorStatus(err)), errorStatus(err))
		return
	}
	// Uploads never change: each one gets a new name.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("Content-Type", http.DetectContentType(data))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(data)
}
