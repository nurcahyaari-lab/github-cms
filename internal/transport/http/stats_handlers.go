package httptransport

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/nurcahyaari/github-cms/internal/port"
	"github.com/nurcahyaari/github-cms/pkg/response"
)

// UpdateStatsSettingsRequest is PUT /api/stats/settings. An empty key keeps the saved one.
type UpdateStatsSettingsRequest struct {
	port.Analytics
	Key string `json:"key"`
}

// handleGetStats is GET /api/stats?days=30: visitors and the most read pages.
func (s *Server) handleGetStats(w http.ResponseWriter, r *http.Request) {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil {
		days = 30
	}
	st, err := s.StatsService.Stats(r.Context(), days)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(st))
}

// handleGetStatsSettings is GET /api/stats/settings.
func (s *Server) handleGetStatsSettings(w http.ResponseWriter, r *http.Request) {
	st, err := s.StatsService.Settings(r.Context())
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(st))
}

// handleUpdateStatsSettings is PUT /api/stats/settings.
func (s *Server) handleUpdateStatsSettings(w http.ResponseWriter, r *http.Request) {
	var req UpdateStatsSettingsRequest
	if err := response.ReadJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Errorf("invalid body: %w", err))
		return
	}
	st, err := s.StatsService.UpdateSettings(r.Context(), req.Analytics, req.Key)
	if err != nil {
		response.Error(w, errorStatus(err), err)
		return
	}
	response.Json(w, response.SetData(st))
}
