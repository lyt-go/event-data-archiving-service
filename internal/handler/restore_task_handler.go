package handler

import (
	"net/http"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/httpx"
)

func (s *Server) registerRestoreTaskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/restores", s.createRestore)
	mux.HandleFunc("GET /api/restores", s.listRestores)
	mux.HandleFunc("GET /api/restores/{id}", s.getRestore)
	mux.HandleFunc("POST /api/restores/{id}/transition", s.transitionRestore)
	mux.HandleFunc("DELETE /api/restores/{id}", s.deleteRestore)
}

type restoreRequest struct {
	ArchiveTaskID string `json:"archive_task_id"`
	RequestedBy   string `json:"requested_by"`
}

func (s *Server) createRestore(w http.ResponseWriter, r *http.Request) {
	var req restoreRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateRestoreTask(model.RestoreTask{ArchiveTaskID: req.ArchiveTaskID, RequestedBy: req.RequestedBy})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listRestores(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RestoreTaskFilter{
		ArchiveTaskID: r.URL.Query().Get("archive_task_id"),
		Status:        r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListRestoreTasks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRestore(w http.ResponseWriter, r *http.Request) {
	t, err := s.svc.GetRestoreTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type transitionRestoreRequest struct {
	To string `json:"to"`
}

func (s *Server) transitionRestore(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionRestoreRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.TransitionRestoreTask(id, req.To)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteRestore(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteRestoreTask(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
