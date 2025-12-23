// request package contains func to handle http service request
// like parsing and filtering request from api service
package request

import (
	"net/http"
	"strconv"
)

type DistrictFilter struct {
	Size         int
	Cursor       string
	Name         string
	Code         string
	CityCode     string
	WithMetaData bool
}

func NewDistrictFilter(Size int, Cursor, Name, Code, CityCode string, WithMetaData bool) *DistrictFilter {
	return &DistrictFilter{Size, Cursor, Name, Code, CityCode, WithMetaData}
}

func NewDistrictFilterFromRequest(r *http.Request) *DistrictFilter {
	cursor := r.URL.Query().Get("c")
	if cursor != "" {
		cursor, _ = DecodeCursor(cursor, []byte(TempSecret))
	}
	return &DistrictFilter{
		Size:         getIntQuery(r, "size", 10),
		Cursor:       cursor,
		Name:         r.URL.Query().Get("name"),
		Code:         r.URL.Query().Get("code"),
		CityCode:     r.URL.Query().Get("province_code"),
		WithMetaData: getBoolQuery(r, "withMetaData", false),
	}
}

type VillageFilter struct {
	Size         int
	Cursor       string
	Name         string
	Code         string
	DistrictCode string
	WithMetaData bool
}

func NewVillageFilter(Size int, Cursor, Name, Code, DistrictCode string, WithMetaData bool) *VillageFilter {
	return &VillageFilter{Size, Cursor, Name, Code, DistrictCode, WithMetaData}
}

func NewVillageFilterFromRequest(r *http.Request) *VillageFilter {
	cursor := r.URL.Query().Get("c")
	if cursor != "" {
		cursor, _ = DecodeCursor(cursor, []byte(TempSecret))
	}
	return &VillageFilter{
		Size:         getIntQuery(r, "size", 10),
		Cursor:       cursor,
		Name:         r.URL.Query().Get("name"),
		Code:         r.URL.Query().Get("code"),
		DistrictCode: r.URL.Query().Get("province_code"),
		WithMetaData: getBoolQuery(r, "withMetaData", false),
	}
}

type CityFilter struct {
	Size         int
	Cursor       string
	Name         string
	Code         string
	ProvinceCode string
	WithMetaData bool
}

func NewCityFilter(Size int, Cursor, Name, Code, ProvinceCode string, WithMetaData bool) *CityFilter {
	return &CityFilter{Size, Cursor, Name, Code, ProvinceCode, WithMetaData}
}

func NewCityFilterFromRequest(r *http.Request) *CityFilter {
	cursor := r.URL.Query().Get("c")
	if cursor != "" {
		cursor, _ = DecodeCursor(cursor, []byte(TempSecret))
	}
	return &CityFilter{
		Size:         getIntQuery(r, "size", 10),
		Cursor:       cursor,
		Name:         r.URL.Query().Get("name"),
		Code:         r.URL.Query().Get("code"),
		ProvinceCode: r.URL.Query().Get("province_code"),
		WithMetaData: getBoolQuery(r, "withMetaData", false),
	}
}

type ProvinceFilter struct {
	Size         int
	Cursor       string
	Name         string
	Code         string
	WithMetaData bool
}

func NewProvinceFilter(Size int, Cursor, Name, Code string, WithMetaData bool) *ProvinceFilter {
	return &ProvinceFilter{Size, Cursor, Name, Code, WithMetaData}
}

func NewProvinceFilterFromRequest(r *http.Request) *ProvinceFilter {
	cursor := r.URL.Query().Get("c")
	if cursor != "" {
		cursor, _ = DecodeCursor(cursor, []byte(TempSecret))
	}
	return &ProvinceFilter{
		Size:         getIntQuery(r, "size", 10),
		Cursor:       cursor,
		Name:         r.URL.Query().Get("name"),
		Code:         r.URL.Query().Get("code"),
		WithMetaData: getBoolQuery(r, "withMetaData", false),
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

func getBoolQuery(r *http.Request, key string, defaultValue bool) bool {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultValue
	}

	b, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return b
}
