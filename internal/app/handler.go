package app

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"rettorio/indorea/internal/db"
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
	p, pagination, err := h.Repo.GetProvinces(filter)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	if p == nil {
		p = []db.Province{}
	}
	pagination.ShipCursor()
	httpResp := NewResponse(p, pagination)
	resInJson, err := json.Marshal(httpResp)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	w.Header().Add("Content-Type", "application/json")
	w.Write(resInJson)
}

func (h *HttpHandler) CityHanlder(w http.ResponseWriter, r *http.Request) {
	filter := request.NewCityFilterFromRequest(r)
	p, pagination, err := h.Repo.GetCities(filter)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	if p == nil {
		p = []db.City{}
	}
	pagination.ShipCursor()
	httpResp := NewResponse(p, pagination)
	resInJson, err := json.Marshal(httpResp)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	w.Header().Add("Content-Type", "application/json")
	w.Write(resInJson)
}

func (h *HttpHandler) DistrictHanlder(w http.ResponseWriter, r *http.Request) {
	filter := request.NewDistrictFilterFromRequest(r)
	p, pagination, err := h.Repo.GetDistricts(filter)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	if p == nil {
		p = []db.District{}
	}
	pagination.ShipCursor()
	httpResp := NewResponse(p, pagination)
	resInJson, err := json.Marshal(httpResp)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	w.Header().Add("Content-Type", "application/json")
	w.Write(resInJson)
}

func (h *HttpHandler) VillageHanlder(w http.ResponseWriter, r *http.Request) {
	filter := request.NewVillageFilterFromRequest(r)
	p, pagination, err := h.Repo.GetVillages(filter)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	if p == nil {
		p = []db.Village{}
	}
	pagination.ShipCursor()
	httpResp := NewResponse(p, pagination)
	resInJson, err := json.Marshal(httpResp)
	if err != nil {
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
	}
	w.Header().Add("Content-Type", "application/json")
	w.Write(resInJson)
}

type HttpResponse[T any] struct {
	Data T                   `json:"data"`
	Meta *request.Pagination `json:"pagination"`
}

func NewResponse[T any](data T, meta *request.Pagination) HttpResponse[T] {
	return HttpResponse[T]{Data: data, Meta: meta}
}
