package httptransport

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// articleService picks the service for the {collection} in the URL: posts or pages.
func (s *Server) articleService(r *http.Request) port.ArticleService {
	if chi.URLParam(r, "collection") == "pages" {
		return s.PageService
	}
	return s.PostService
}

// handleListArticles is GET /api/{collection}. Newest first, without bodies.
func (s *Server) handleListArticles(w http.ResponseWriter, r *http.Request) {
	items, err := s.articleService(r).List(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(newArticleListResponse(items)))
}

// handleGetArticle is GET /api/{collection}/{slug}.
func (s *Server) handleGetArticle(w http.ResponseWriter, r *http.Request) {
	a, err := s.articleService(r).Get(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(newArticleResponse(a)))
}

// handleCreateArticle is POST /api/{collection}.
func (s *Server) handleCreateArticle(w http.ResponseWriter, r *http.Request) {
	var req ArticleRequest
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	a, err := s.articleService(r).Create(r.Context(), req.article())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetHttpCode[ArticleResponse](http.StatusCreated), response.SetData(newArticleResponse(a)))
}

// handleUpdateArticle is PUT /api/{collection}/{slug}.
func (s *Server) handleUpdateArticle(w http.ResponseWriter, r *http.Request) {
	var req ArticleRequest
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}

	a, err := s.articleService(r).Update(r.Context(), chi.URLParam(r, "slug"), req.article())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(newArticleResponse(a)))
}

// handleDeleteArticle is DELETE /api/{collection}/{slug}.
func (s *Server) handleDeleteArticle(w http.ResponseWriter, r *http.Request) {
	if err := s.articleService(r).Delete(r.Context(), chi.URLParam(r, "slug")); err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetMessage[any]("deleted"))
}
