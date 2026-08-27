package handler

import (
	"net/http"

	"dataarchiving/internal/model"
	"dataarchiving/pkg/httpx"
)

func (s *Server) registerArchiveRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/records", s.listRecords)
	mux.HandleFunc("GET /api/records/{id}", s.getRecord)
	mux.HandleFunc("DELETE /api/records/{id}", s.deleteRecord)
}

func (s *Server) listRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.ArchiveRecordFilter{
		TaskID:   r.URL.Query().Get("task_id"),
		SourceID: r.URL.Query().Get("source_id"),
	}
	items, total, err := s.svc.ListArchiveRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRecord(w http.ResponseWriter, r *http.Request) {
	rec, err := s.svc.GetArchiveRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, rec)
}

func (s *Server) deleteRecord(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteArchiveRecord(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
