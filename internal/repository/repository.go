package repository

import (
	"database/sql"
	"math"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/request"
	"strconv"
	"strings"
)

type MetaEndpoint struct {
	TotalPage int    `json:"total_page"`
	PageSize  int    `json:"page_size"`
	Page      int    `json:"page"`
	LastArea  string `json:"last_cursor"`
}

type Repository struct {
	DB *sql.DB
}

var TempSecret = "TEMPORARY_SECRET"

func NewRepository(DB *sql.DB) *Repository {
	return &Repository{DB}
}

func (r *Repository) GetProvinces(filter *request.ProvinceFilter) ([]db.Province, MetaEndpoint, error) {
	baseQuery := "SELECT id,code,name FROM provinces"
	var (
		conditions []string
		args       []any
		meta       MetaEndpoint
	)
	if filter.Code != "" {
		// select one province with detail
		conditions = append(conditions, "code = ?")
		args = append(args, filter.Code)
	}
	if filter.Name != "" {
		// start querying with name parameter
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+filter.Name+"%")
	}
	if filter.LastCode != "" {
		// start querying with cursor based pagination
		conditions = append(conditions, "code > ?")
		args = append(args, filter.LastCode)
	}

	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	baseQuery += " ORDER BY code ASC"
	baseQuery += " LIMIT ?"
	args = append(args, filter.Size)

	if filter.Page > 0 && filter.LastCode == "" {
		offset := (filter.Page - 1) * filter.Size
		baseQuery += " OFFSET ?"
		args = append(args, offset)
	}

	rows, err := r.DB.Query(baseQuery, args...)
	if err != nil {
		return nil, meta, err
	}
	var provinces []db.Province
	for rows.Next() {
		var p db.Province
		if err := rows.Scan(&p.ID, &p.Code, &p.Name); err != nil {
			return nil, meta, err
		}
		provinces = append(provinces, p)
	}

	if len(provinces) > 0 {
		meta.LastArea = EncodeCursor(strconv.FormatInt(provinces[len(provinces)-1].Code, 10), []byte(TempSecret))
		meta.Page = filter.Page
		meta.PageSize = filter.Size
		var totalRow int
		err := r.DB.QueryRow("SELECT COUNT(id) FROM provinces").Scan(&totalRow)
		if err != nil {
			return provinces, meta, err
		}
		meta.TotalPage = int(math.Ceil(float64(totalRow) / float64(filter.Size)))
	}

	return provinces, meta, nil
}

func (r *Repository) GetCities(filter *request.CityFilter) ([]db.City, MetaEndpoint, error) {
	baseQuery := "SELECT id,code,province_code,name FROM cities"
	var (
		conditions []string
		args       []any
		meta       MetaEndpoint
	)

	if filter.Code != "" {
		conditions = append(conditions, "code = ?")
		args = append(args, filter.Code)
	}

	if filter.ProvinceCode != "" {
		conditions = append(conditions, "province_code = ?")
		args = append(args, filter.ProvinceCode)
	}

	if filter.Name != "" {
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+filter.Name+"%")
	}

	if filter.LastCode != "" && filter.Page == 0 {
		conditions = append(conditions, "code > ?")
		args = append(args, filter.LastCode)
	}
	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	baseQuery += " ORDER BY code ASC LIMIT ?"
	args = append(args, filter.Size)

	if filter.Page > 0 && filter.LastCode == "" {
		offset := (filter.Page - 1) * filter.Size
		baseQuery += " OFFSET ?"
		args = append(args, offset)
	}
	rows, err := r.DB.Query(baseQuery, args...)
	if err != nil {
		return nil, meta, err
	}
	var cities []db.City
	for rows.Next() {
		var c db.City
		rows.Scan(&c.ID, &c.Code, &c.ProvinceCode, &c.Name)
		cities = append(cities, c)
	}
	if len(cities) > 0 {
		meta.Page = filter.Page
		meta.LastArea = EncodeCursor(strconv.FormatInt(cities[len(cities)-1].Code, 10), []byte(TempSecret))
		meta.PageSize = filter.Size
		var totalRow int
		err = r.DB.QueryRow("SELECT COUNT(id) FROM cities").Scan(&totalRow)
		if err != nil {
			return cities, meta, err
		}
		meta.TotalPage = int(math.Ceil(float64(totalRow) / float64(filter.Size)))
	}
	return cities, meta, nil
}

func (r *Repository) GetDistrict(filter *request.DistrictFilter) ([]db.District, MetaEndpoint, error) {
	baseQuery := "SELECT id,code,city_code,name FROM districts"
	var (
		conditions []string
		args       []any
		meta       MetaEndpoint
	)
	if filter.Code != "" {
		conditions = append(conditions, "code = ?")
		args = append(args, filter.Code)
	}
	if filter.Name != "" {
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+filter.Name+"%")
	}
	if filter.CityCode != "" {
		conditions = append(conditions, "city_code = ?")
		args = append(args, filter.CityCode)
	}
	if filter.LastCode != "" && filter.Page == 0 {
		conditions = append(conditions, "code > ?")
		args = append(args, filter.LastCode)
	}
	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	baseQuery += " ORDER BY code ASC LIMIT ?"
	args = append(args, filter.Size)
	if filter.Page > 0 && filter.LastCode == "" {
		offset := (filter.Page - 1) * filter.Size
		baseQuery += " OFFSET ?"
		args = append(args, offset)
	}

	// execute the query
	rows, err := r.DB.Query(baseQuery, args...)
	if err != nil {
		return nil, meta, nil
	}
	var districts []db.District
	for rows.Next() {
		var d db.District
		rows.Scan(&d.ID, &d.Code, &d.CityCode, &d.Name)
		districts = append(districts, d)
	}
	if len(districts) > 0 {
		meta.PageSize = filter.Size
		meta.Page = filter.Page
		meta.LastArea = EncodeCursor(strconv.FormatInt(districts[len(districts)-1].Code, 10), []byte(TempSecret))
		var totalRows int
		err = r.DB.QueryRow("SELECT count(id) FROM districts").Scan(&totalRows)
		if err != nil {
			return districts, meta, err
		}
		meta.TotalPage = int(math.Ceil(float64(totalRows) / float64(filter.Size)))
	}
	return districts, meta, nil
}

func (r *Repository) GetVillages(filter *request.VillageFilter) ([]db.Village, MetaEndpoint, error) {
	baseQuery := "SELECT id,code,district_code,name FROM villages"
	var (
		conditions []string
		args       []any
		meta       MetaEndpoint
	)
	if filter.Code != "" {
		conditions = append(conditions, "code = ?")
		args = append(args, filter.Code)
	}
	if filter.Name != "" {
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+filter.Name+"%")
	}
	if filter.DistrictCode != "" {
		conditions = append(conditions, "district_code = ?")
		args = append(args, filter.DistrictCode)
	}
	if filter.LastCode != "" && filter.Page == 0 {
		conditions = append(conditions, "code > ?")
		args = append(args, filter.LastCode)
	}
	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	baseQuery += " ORDER BY code ASC LIMIT ?"
	args = append(args, filter.Size)

	if filter.LastCode != "" && filter.LastCode == "" {
		offset := (filter.Page - 1) * filter.Size
		baseQuery += " OFFSET ?"
		args = append(args, offset)
	}

	// execute
	rows, err := r.DB.Query(baseQuery, args...)
	if err != nil {
		return nil, meta, err
	}
	var villages []db.Village
	for rows.Next() {
		var v db.Village
		rows.Scan(&v.ID, &v.Code, &v.DistrictCode, &v.Name)
		villages = append(villages, v)
	}
	if len(villages) > 0 {
		meta.Page = filter.Page
		meta.PageSize = filter.Size
		meta.LastArea = EncodeCursor(strconv.FormatInt(villages[len(villages)-1].Code, 10), []byte(TempSecret))
		var totalRow int
		err = r.DB.QueryRow("SELECT count(id) FROM villages").Scan(&totalRow)
		if err != nil {
			return villages, meta, err
		}
		meta.TotalPage = int(math.Ceil(float64(totalRow) / float64(filter.Size)))
	}
	return villages, meta, nil
}
