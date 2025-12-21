// request package contains func to handle http service request
// like parsing and filtering request from api service
package request

import (
	"net/http"
	"strconv"
)

type DistrictFilter struct {
	Page     int
	Size     int
	LastCode string
	Name     string
	Code     string
	CityCode string
}

func NewDistrictFilter(Page, size int, LastCode, Name, Code, CityCode string) *DistrictFilter {
	Size := 10
	if size > 0 {
		Size = size
	}
	return &DistrictFilter{Page, Size, LastCode, Name, Code, CityCode}
}

type VillageFilter struct {
	Page         int
	Size         int
	LastCode     string
	Name         string
	Code         string
	DistrictCode string
}

func NewVillageFilter(Page, size int, LastCode, Name, Code, DistrictCode string) *VillageFilter {
	Size := 10
	if size > 0 {
		Size = size
	}
	return &VillageFilter{Page, Size, LastCode, Name, Code, DistrictCode}
}

type CityFilter struct {
	Page         int
	Size         int
	LastCode     string
	Name         string
	Code         string
	ProvinceCode string
}

func NewCityFilter(Page, Size int, LastCode, Name, Code, ProvinceCode string) *CityFilter {
	return &CityFilter{Page, Size, LastCode, Name, Code, ProvinceCode}
}

type ProvinceFilter struct {
	Page     int
	Size     int
	LastCode string
	Name     string
	Code     string
}

func NewProvinceFilter(Page, Size int, LastCode, Name, Code string) *ProvinceFilter {
	return &ProvinceFilter{Page, Size, LastCode, Name, Code}
}

func NewProvinceFilterFromRequest(r *http.Request) *ProvinceFilter {
	return &ProvinceFilter{
		Page:     getIntQuery(r, "page", 0),
		Size:     getIntQuery(r, "size", 10),
		LastCode: r.URL.Query().Get("last_code"),
		Name:     r.URL.Query().Get("name"),
		Code:     r.URL.Query().Get("code"),
	}
}

func getIntQuery(r *http.Request, key string, defaultVal int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return i
}
