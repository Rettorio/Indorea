package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/log"
	"rettorio/indorea/internal/repository"
	"rettorio/indorea/internal/request"
	"sync"
)

type HttpHandler struct {
	Repo *repository.Repository
}

func NewHttpHandler(db *sql.DB) *HttpHandler {
	return &HttpHandler{Repo: repository.NewRepository(db)}
}

func (h *HttpHandler) ProvinceHandler(w http.ResponseWriter, r *http.Request) {
	filter, err := request.NewProvinceFilterFromRequest(r)
	if err != nil {
		errResp := NewErrorResponse[[]db.Province](422, err.Error())
		WriteJSON(w, errResp, 422)
		return
	}
	p, pagination, err := h.Repo.GetProvinces(filter)
	if err != nil {
		log.FileLog.Warnf("[http] Failed to get provinces %s", err.Error())
		errResp := NewErrorResponse[[]db.Province](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	if p == nil {
		p = []db.Province{}
	}
	httpResp, err := NewResponse(p, pagination)
	if err != nil {
		//return 500 internal server error & write log about failed to encode cursor
		log.FileLog.Warnf("[http] Failed to encode provinces cursor %s", err.Error())
		errResp := NewErrorResponse[[]db.Province](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	// safe to pass cursor to etag since cursor encoding logic happened in NewResponse func
	writeCacheTag(w, "province", pagination)
	WriteJSON(w, httpResp, 200)
}

func (h *HttpHandler) CityHanlder(w http.ResponseWriter, r *http.Request) {
	filter, err := request.NewCityFilterFromRequest(r)
	if err != nil {
		errResp := NewErrorResponse[[]db.City](422, err.Error())
		WriteJSON(w, errResp, 422)
		return
	}
	p, pagination, err := h.Repo.GetCities(filter)
	if err != nil {
		log.FileLog.Warnf("[http] Failed to get cities %s", err.Error())
		errResp := NewErrorResponse[[]db.City](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	if p == nil {
		p = []db.City{}
	}
	httpResp, err := NewResponse(p, pagination)
	if err != nil {
		//return 500 internal server error & write log about failed to encode cursor
		log.FileLog.Warnf("[http] Failed to encode cities cursor %s", err.Error())
		errResp := NewErrorResponse[[]db.City](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	// safe to pass cursor to etag since cursor encoding logic happened in NewResponse func
	writeCacheTag(w, "city", pagination)
	WriteJSON(w, httpResp, 200)
}

func (h *HttpHandler) DistrictHanlder(w http.ResponseWriter, r *http.Request) {
	filter, err := request.NewDistrictFilterFromRequest(r)
	if err != nil {
		errResp := NewErrorResponse[[]db.District](422, err.Error())
		WriteJSON(w, errResp, 422)
		return
	}
	p, pagination, err := h.Repo.GetDistricts(filter)
	if err != nil {
		log.FileLog.Warnf("[http] Failed to get districts %s", err.Error())
		errResp := NewErrorResponse[[]db.District](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	if p == nil {
		p = []db.District{}
	}
	httpResp, err := NewResponse(p, pagination)
	if err != nil {
		//return 500 internal server error & write log about failed to encode cursor
		log.FileLog.Warnf("[http] Failed to encode districts cursor %s", err.Error())
		errResp := NewErrorResponse[[]db.District](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	// safe to pass cursor to etag since cursor encoding logic happened in NewResponse func
	writeCacheTag(w, "district", pagination)
	WriteJSON(w, httpResp, 200)
}

func (h *HttpHandler) VillageHanlder(w http.ResponseWriter, r *http.Request) {
	// TODO : filter validation logic
	filter, err := request.NewVillageFilterFromRequest(r)
	if err != nil {
		errResp := NewErrorResponse[[]db.Village](422, err.Error())
		WriteJSON(w, errResp, 422)
		return
	}
	p, pagination, err := h.Repo.GetVillages(filter)
	if err != nil {
		log.FileLog.Warnf("[http] Failed to get villages %s", err.Error())
		errResp := NewErrorResponse[[]db.Village](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	if p == nil {
		p = []db.Village{}
	}
	httpResp, err := NewResponse(p, pagination)
	if err != nil {
		//return 500 internal server error & write log about failed to encode cursor
		log.FileLog.Warnf("[http] Failed to encode villages cursor %s", err.Error())
		errResp := NewErrorResponse[[]db.Village](500, "Failed to process response.")
		WriteJSON(w, errResp, 500)
		return
	}
	writeCacheTag(w, "village", pagination)
	WriteJSON(w, httpResp, 200)
}

type HttpResponse[T any] struct {
	Data  T                   `json:"data,omitempty"`
	Meta  *request.Pagination `json:"pagination,omitempty"`
	Error *ApiError           `json:"error,omitempty"`
}

type ApiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewResponse[T any](data T, meta *request.Pagination) (HttpResponse[T], error) {
	if err := meta.ShipCursor(); err != nil {
		return HttpResponse[T]{}, err
	}
	return HttpResponse[T]{Data: data, Meta: meta}, nil
}

func NewErrorResponse[T any](code int, message string) HttpResponse[T] {
	return HttpResponse[T]{
		Error: &ApiError{
			Code:    code,
			Message: message,
		},
	}
}

func writeCacheTag(w http.ResponseWriter, resourceName string, pagination *request.Pagination) {
	n := "end"
	if pagination.HasMore {
		n = pagination.Next
	}
	w.Header().Set("ETag", fmt.Sprintf("%s-size-%d-n-%s", resourceName, pagination.Limit, n))
}

var (
	cachedCacheAge    string
	parseCacheAgeOnce sync.Once
)

func getCacheAge() string {
	parseCacheAgeOnce.Do(func() {
		age := os.Getenv("CACHE_HTTP_MAX_AGE")
		if age == "" {
			age = "7200" // 2 hour
		}
		cachedCacheAge = age
	})
	return cachedCacheAge
}

func WriteJSON[T any](w http.ResponseWriter, resp HttpResponse[T], statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public,max-age="+getCacheAge()+", stale-while-revalidate=1200")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// fallback if encoding fails
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
