package repository

import (
	"database/sql"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/request"
	"strconv"
	"strings"
)

type MetaEndpoint struct {
	TotalPage int    `json:"total_page"`
	PageSize  int    `json:"page_size"`
	Page      int    `json:"current_page"`
	LastArea  string `json:"last_cursor"`
}

type Repository struct {
	DB *sql.DB
}

var TempSecret = "TEMPORARY_SECRET"

func NewRepository(DB *sql.DB) *Repository {
	return &Repository{DB}
}

func (r *Repository) GetProvinces(filter *request.ProvinceFilter) ([]db.Province, *request.Pagination, error) {
	var baseQuery strings.Builder
	baseQuery.WriteString("SELECT id,code,name")
	if filter.WithMetaData {
		baseQuery.WriteString(",meta")
	}
	baseQuery.WriteString(" FROM provinces")
	var (
		conditions []string
		args       []any
		pagination request.Pagination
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
	if filter.Cursor != "" {
		// start querying with cursor based pagination
		conditions = append(conditions, "code > ?")
		args = append(args, filter.Cursor)
	}

	if len(conditions) > 0 {
		baseQuery.WriteString(" WHERE " + strings.Join(conditions, " AND "))
	}
	baseQuery.WriteString(" ORDER BY code ASC")
	baseQuery.WriteString(" LIMIT ?")
	args = append(args, filter.Size+1)
	var provinces []db.Province

	rows, err := r.DB.Query(baseQuery.String(), args...)
	if err != nil {
		return nil, &pagination, err
	}
	for rows.Next() {
		var p db.Province
		if filter.WithMetaData {
			var metadata string
			if err := rows.Scan(&p.ID, &p.Code, &p.Name, &metadata); err != nil {
				return nil, &pagination, err
			}
			metaArea, _ := db.NewMetaAreaFromJson(metadata)
			p.Meta = metaArea
		} else {
			if err := rows.Scan(&p.ID, &p.Code, &p.Name); err != nil {
				return nil, &pagination, err

			}
		}
		provinces = append(provinces, p)
	}

	pagination.Limit = filter.Size
	if len(provinces) > 0 {
		pagination.HasMore = len(provinces) > filter.Size
		if pagination.HasMore {
			provinces = provinces[:len(provinces)-1]
			pagination.Next = strconv.FormatInt(provinces[len(provinces)-1].Code, 10)
		} else {
			pagination.Next = ""
		}
	}

	return provinces, &pagination, nil
}

func (r *Repository) GetCities(filter *request.CityFilter) ([]db.City, *request.Pagination, error) {
	var baseQuery strings.Builder
	baseQuery.WriteString("SELECT id,code,province_code,name")
	if filter.WithMetaData {
		baseQuery.WriteString(",meta")
	}
	baseQuery.WriteString(" FROM cities")
	var (
		conditions []string
		args       []any
		pagination request.Pagination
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

	if filter.Cursor != "" {
		conditions = append(conditions, "code > ?")
		args = append(args, filter.Cursor)
	}
	if len(conditions) > 0 {
		baseQuery.WriteString(" WHERE " + strings.Join(conditions, " AND "))
	}
	baseQuery.WriteString(" ORDER BY code ASC LIMIT ?")
	args = append(args, filter.Size+1)
	rows, err := r.DB.Query(baseQuery.String(), args...)
	if err != nil {
		return nil, &pagination, err
	}
	var cities []db.City
	for rows.Next() {
		var c db.City
		if filter.WithMetaData {
			var metadata string
			if err := rows.Scan(&c.ID, &c.Code, &c.ProvinceCode, &c.Name, &metadata); err != nil {
				return nil, &pagination, err
			}
			metaArea, _ := db.NewMetaAreaFromJson(metadata)
			c.Meta = metaArea
		} else {
			if err := rows.Scan(&c.ID, &c.Code, &c.ProvinceCode, &c.Name); err != nil {
				return nil, &pagination, err
			}
		}
		cities = append(cities, c)
	}
	pagination.Limit = filter.Size
	if len(cities) > 0 {
		pagination.HasMore = len(cities) > filter.Size
		if pagination.HasMore {
			cities = cities[:len(cities)-1]
			pagination.Next = strconv.FormatInt(cities[len(cities)-1].Code, 10)
		} else {
			pagination.Next = ""
		}
	}
	return cities, &pagination, nil
}

func (r *Repository) GetDistricts(filter *request.DistrictFilter) ([]db.District, *request.Pagination, error) {
	var baseQuery strings.Builder
	baseQuery.WriteString("SELECT id,code,city_code,name")
	if filter.WithMetaData {
		baseQuery.WriteString(",meta")
	}
	baseQuery.WriteString(" FROM districts")
	var (
		conditions []string
		args       []any
		pagination request.Pagination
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
	if filter.Cursor != "" {
		conditions = append(conditions, "code > ?")
		args = append(args, filter.Cursor)
	}
	if len(conditions) > 0 {
		baseQuery.WriteString(" WHERE " + strings.Join(conditions, " AND "))
	}
	baseQuery.WriteString(" ORDER BY code ASC LIMIT ?")
	args = append(args, filter.Size+1)
	pagination.Limit = filter.Size

	// execute the query
	rows, err := r.DB.Query(baseQuery.String(), args...)
	if err != nil {
		return nil, &pagination, nil
	}
	var districts []db.District
	for rows.Next() {
		var d db.District
		if filter.WithMetaData {
			var metadata string
			if err := rows.Scan(&d.ID, &d.Code, &d.CityCode, &d.Name, &metadata); err != nil {
				return nil, &pagination, err
			}
			metaArea, _ := db.NewMetaAreaFromJson(metadata)
			d.Meta = metaArea
		} else {
			if err := rows.Scan(&d.ID, &d.Code, &d.CityCode, &d.Name); err != nil {
				return nil, &pagination, err
			}
		}
		districts = append(districts, d)
	}
	if len(districts) > 0 {
		pagination.HasMore = len(districts) > filter.Size
		if pagination.HasMore {
			districts = districts[:len(districts)-1]
			pagination.Next = strconv.FormatInt(districts[len(districts)-1].Code, 10)
		} else {
			pagination.Next = ""
		}
	}
	return districts, &pagination, nil
}

func (r *Repository) GetVillages(filter *request.VillageFilter) ([]db.Village, *request.Pagination, error) {
	var baseQuery strings.Builder
	baseQuery.WriteString("SELECT id,code,district_code,name")
	if filter.WithMetaData {
		baseQuery.WriteString(",meta")
	}
	baseQuery.WriteString(" FROM villages")
	var (
		conditions []string
		args       []any
		pagination request.Pagination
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
	if filter.Cursor != "" {
		conditions = append(conditions, "code > ?")
		args = append(args, filter.Cursor)
	}
	if len(conditions) > 0 {
		baseQuery.WriteString(" WHERE " + strings.Join(conditions, " AND "))
	}
	baseQuery.WriteString(" ORDER BY code ASC LIMIT ?")
	args = append(args, filter.Size+1)
	pagination.Limit = filter.Size

	// execute
	rows, err := r.DB.Query(baseQuery.String(), args...)
	if err != nil {
		return nil, &pagination, err
	}
	var villages []db.Village
	for rows.Next() {
		var v db.Village
		// rows.Scan(&v.ID, &v.Code, &v.DistrictCode, &v.Name)
		if filter.WithMetaData {
			var metadata string
			if err := rows.Scan(&v.ID, &v.Code, &v.DistrictCode, &v.Name, &metadata); err != nil {
				return nil, &pagination, err
			}
			metaArea, _ := db.NewMetaAreaFromJson(metadata)
			v.Meta = metaArea
		} else {
			if err := rows.Scan(&v.ID, &v.Code, &v.DistrictCode, &v.Name); err != nil {
				return nil, &pagination, err
			}
		}
		villages = append(villages, v)
	}
	if len(villages) > 0 {
		pagination.HasMore = len(villages) > filter.Size
		if pagination.HasMore {
			villages = villages[:len(villages)-1]
			pagination.Next = strconv.FormatInt(villages[len(villages)-1].Code, 10)
		} else {
			pagination.Next = ""
		}
	}
	return villages, &pagination, nil
}
