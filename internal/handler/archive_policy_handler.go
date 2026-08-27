package handler

import (
	"net/http"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/httpx"
)

func (s *Server) registerArchivePolicyRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/policies", s.createPolicy)
	mux.HandleFunc("GET /api/policies", s.listPolicies)
	mux.HandleFunc("GET /api/policies/{id}", s.getPolicy)
	mux.HandleFunc("PUT /api/policies/{id}", s.updatePolicy)
	mux.HandleFunc("DELETE /api/policies/{id}", s.deletePolicy)
}

type policyRequest struct {
	Name           string `json:"name"`
	Source         string `json:"source"`
	RetentionDays  int    `json:"retention_days"`
	TargetBucketID string `json:"target_bucket_id"`
	Schedule       string `json:"schedule"`
	Enabled        bool   `json:"enabled"`
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	var req policyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.CreateArchivePolicy(model.ArchivePolicy{
		Name: req.Name, Source: req.Source, RetentionDays: req.RetentionDays,
		TargetBucketID: req.TargetBucketID, Schedule: req.Schedule, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, p)
}

func (s *Server) listPolicies(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ArchivePolicyFilter{Keyword: r.URL.Query().Get("keyword")}
	if v := r.URL.Query().Get("enabled"); v != "" {
		b := v == "true" || v == "1"
		filter.Enabled = &b
	}
	items, total, err := s.svc.ListArchivePolicies(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getPolicy(w http.ResponseWriter, r *http.Request) {
	p, err := s.svc.GetArchivePolicy(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) updatePolicy(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req policyRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	p, err := s.svc.UpdateArchivePolicy(id, model.ArchivePolicy{
		Name: req.Name, Source: req.Source, RetentionDays: req.RetentionDays,
		TargetBucketID: req.TargetBucketID, Schedule: req.Schedule, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, p)
}

func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteArchivePolicy(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
