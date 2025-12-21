package app

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"rettorio/indorea/internal/repository"
	"rettorio/indorea/internal/request"
)

type HttpHandler struct {
	Repo *repository.Repository
}

func NewHttpHandler(db *sql.DB) *HttpHandler {
	return &HttpHandler{Repo: repository.NewRepository(db)}
}

func (h *HttpHandler) ProvinceHandler(w http.ResponseWriter, r *http.Request) {
	filter := request.NewProvinceFilterFromRequest(r)
	p, meta, err := h.Repo.GetProvinces(filter)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	httpResp := NewResponse(p, meta)
	resInJson, err := json.Marshal(httpResp)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	w.Header().Add("Content-Type", "application/json")
	w.Write(resInJson)

}

type HttpResponse[T any] struct {
	Data T                       `json:"data"`
	Meta repository.MetaEndpoint `json:"meta"`
}

func NewResponse[T any](data T, meta repository.MetaEndpoint) HttpResponse[T] {
	return HttpResponse[T]{Data: data, Meta: meta}
}
