package handler

import (
	"net/http"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/httpx"
)

func (s *Server) registerArchiveTaskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/tasks", s.createTask)
	mux.HandleFunc("GET /api/tasks", s.listTasks)
	mux.HandleFunc("GET /api/tasks/{id}", s.getTask)
	mux.HandleFunc("POST /api/tasks/{id}/transition", s.transitionTask)
	mux.HandleFunc("POST /api/tasks/{id}/complete", s.completeTask)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.deleteTask)
}

type archiveTaskRequest struct {
	PolicyID     string `json:"policy_id"`
	TotalRecords int    `json:"total_records"`
}

func (s *Server) createTask(w http.ResponseWriter, r *http.Request) {
	var req archiveTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CreateArchiveTask(model.ArchiveTask{PolicyID: req.PolicyID, TotalRecords: req.TotalRecords})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, t)
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ArchiveTaskFilter{
		PolicyID: r.URL.Query().Get("policy_id"),
		Status:   r.URL.Query().Get("status"),
	}
	items, total, err := s.svc.ListArchiveTasks(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getTask(w http.ResponseWriter, r *http.Request) {
	t, err := s.svc.GetArchiveTask(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type transitionTaskRequest struct {
	To string `json:"to"`
}

func (s *Server) transitionTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transitionTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.TransitionArchiveTask(id, req.To)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

type completeTaskRequest struct {
	SourceIDs []string `json:"source_ids"`
	Summary   string   `json:"summary"`
}

func (s *Server) completeTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req completeTaskRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	t, err := s.svc.CompleteArchiveTask(id, req.SourceIDs, req.Summary)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, t)
}

func (s *Server) deleteTask(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteArchiveTask(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
