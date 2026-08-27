package handler

import (
	"net/http"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/httpx"
)

func (s *Server) registerRetentionRuleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/retention-rules", s.createRetentionRule)
	mux.HandleFunc("GET /api/retention-rules", s.listRetentionRules)
	mux.HandleFunc("GET /api/retention-rules/{id}", s.getRetentionRule)
	mux.HandleFunc("PUT /api/retention-rules/{id}", s.updateRetentionRule)
	mux.HandleFunc("DELETE /api/retention-rules/{id}", s.deleteRetentionRule)
}

type retentionRuleRequest struct {
	Name       string `json:"name"`
	MaxAgeDays int    `json:"max_age_days"`
	Action     string `json:"action"`
	Enabled    bool   `json:"enabled"`
}

func (s *Server) createRetentionRule(w http.ResponseWriter, r *http.Request) {
	var req retentionRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.CreateRetentionRule(model.RetentionRule{
		Name: req.Name, MaxAgeDays: req.MaxAgeDays, Action: req.Action, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, rule)
}

func (s *Server) listRetentionRules(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RetentionRuleFilter{Action: r.URL.Query().Get("action")}
	if v := r.URL.Query().Get("enabled"); v != "" {
		b := v == "true" || v == "1"
		filter.Enabled = &b
	}
	items, total, err := s.svc.ListRetentionRules(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRetentionRule(w http.ResponseWriter, r *http.Request) {
	rule, err := s.svc.GetRetentionRule(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

func (s *Server) updateRetentionRule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req retentionRuleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	rule, err := s.svc.UpdateRetentionRule(id, model.RetentionRule{
		Name: req.Name, MaxAgeDays: req.MaxAgeDays, Action: req.Action, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rule)
}

func (s *Server) deleteRetentionRule(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRetentionRule(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
