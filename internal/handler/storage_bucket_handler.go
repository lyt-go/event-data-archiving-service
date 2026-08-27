package handler

import (
	"net/http"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/httpx"
)

func (s *Server) registerStorageBucketRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/buckets", s.createBucket)
	mux.HandleFunc("GET /api/buckets", s.listBuckets)
	mux.HandleFunc("GET /api/buckets/{id}", s.getBucket)
	mux.HandleFunc("PUT /api/buckets/{id}", s.updateBucket)
	mux.HandleFunc("DELETE /api/buckets/{id}", s.deleteBucket)
}

type bucketRequest struct {
	Name          string `json:"name"`
	Type          string `json:"type"`
	Path          string `json:"path"`
	CapacityBytes int64  `json:"capacity_bytes"`
	UsedBytes     int64  `json:"used_bytes"`
}

func (s *Server) createBucket(w http.ResponseWriter, r *http.Request) {
	var req bucketRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.CreateStorageBucket(model.StorageBucket{
		Name: req.Name, Type: req.Type, Path: req.Path, CapacityBytes: req.CapacityBytes, UsedBytes: req.UsedBytes,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, b)
}

func (s *Server) listBuckets(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.StorageBucketFilter{
		Type:    r.URL.Query().Get("type"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListStorageBuckets(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getBucket(w http.ResponseWriter, r *http.Request) {
	b, err := s.svc.GetStorageBucket(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) updateBucket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req bucketRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.UpdateStorageBucket(id, model.StorageBucket{
		Name: req.Name, Type: req.Type, Path: req.Path, CapacityBytes: req.CapacityBytes, UsedBytes: req.UsedBytes,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, b)
}

func (s *Server) deleteBucket(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteStorageBucket(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
