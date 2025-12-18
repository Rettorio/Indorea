package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Province struct {
	Code      int64
	Name      string
	Meta      MetaArea
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (p *Province) toInsertArgs() []any {
	metaString := "{}"
	meta_enc, err := json.Marshal(p.Meta)
	if err == nil {
		metaString = string(meta_enc)
	} else {
		FileLog.Warn("[seeding]> failed to marshal area : ", err)
	}
	return []any{
		p.Code,
		p.Name,
		metaString,
		p.CreatedAt,
		p.UpdatedAt,
	}
}

func NewProvince(csvLine []string) *Province {
	lat := csvLine[len(csvLine)-2]
	long := csvLine[len(csvLine)-1]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		FileLog.Warn("[seeding]> error when parsing code from province", err)
	}
	meta, errors := NewMetaArea(lat, long)
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for Province %d ", code)
			FileLog.Warn(logHeader, errors[i])
		}
	}
	return &Province{
		Code:      code,
		Meta:      *meta,
		Name:      csvLine[1],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

type City struct {
	Code         int64
	ProvinceCode int64
	Name         string
	Meta         MetaArea
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (c *City) toInsertArgs() []any {
	metaString := "{}"
	meta_enc, err := json.Marshal(c.Meta)
	if err == nil {
		metaString = string(meta_enc)
	}
	return []any{
		c.Code,
		c.ProvinceCode,
		c.Name,
		metaString,
		c.CreatedAt,
		c.UpdatedAt,
	}
}

func NewCity(csvLine []string) *City {
	lat := csvLine[len(csvLine)-2]
	long := csvLine[len(csvLine)-1]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	provCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	meta, errors := NewMetaArea(lat, long)
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for City %d ", code)
			FileLog.Warn(logHeader, errors[i])
		}
	}
	return &City{
		Code:         code,
		ProvinceCode: provCode,
		Name:         csvLine[2],
		Meta:         *meta,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

type District struct {
	Code      int64
	CityCode  int64
	Name      string
	Meta      MetaArea
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (d *District) toInsertArgs() []any {
	metaString := "{}"
	meta_enc, err := json.Marshal(d.Meta)
	if err == nil {
		metaString = string(meta_enc)
	}
	return []any{
		d.Code,
		d.CityCode,
		d.Name,
		metaString,
		d.CreatedAt,
		d.UpdatedAt,
	}
}

func NewDistrict(csvLine []string) *District {
	lat := csvLine[len(csvLine)-2]
	long := csvLine[len(csvLine)-1]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		FileLog.Warn("[seeding]> error when parsing code from District", err)
	}
	cityCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		FileLog.Warn(
			fmt.Sprintf("[seeding]> error when parsing city_code from District %d ", code),
			err,
		)
	}
	meta, errors := NewMetaArea(lat, long)
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for district %d ", code)
			FileLog.Warn(logHeader, errors[i])
		}
	}
	return &District{
		Code:      code,
		CityCode:  cityCode,
		Name:      csvLine[2],
		Meta:      *meta,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

type Village struct {
	Code         int64
	DistrictCode int64
	Name         string
	Meta         MetaArea
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (v *Village) toInsertArgs() []any {
	metaString := "{}"
	meta_enc, err := json.Marshal(v.Meta)
	if err == nil {
		metaString = string(meta_enc)
	}
	return []any{
		v.Code,
		v.DistrictCode,
		v.Name,
		metaString,
		v.CreatedAt,
		v.UpdatedAt,
	}
}

func NewVillage(csvLine []string) *Village {
	lat := csvLine[len(csvLine)-3]
	long := csvLine[len(csvLine)-2]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	districtCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	meta, errors := NewMetaArea(lat, long, csvLine[len(csvLine)-1])
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for district %d ", code)
			FileLog.Warn(logHeader, errors[i])
		}
	}
	return &Village{
		Code:         code,
		DistrictCode: districtCode,
		Name:         csvLine[2],
		Meta:         *meta,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

type MetaArea struct {
	Lat  float64 `json:"lat"`
	Long float64 `json:"long"`
	Post string  `json:"post"`
}

const fallbackFloat = 0.0

func NewMetaArea(params ...string) (*MetaArea, []error) {
	latFloat, err := strconv.ParseFloat(params[0], 64)
	var errors []error
	if err != nil {
		errors = append(errors, fmt.Errorf("failed to fetch float value in latitude string : %w", err))
		latFloat = fallbackFloat
	}
	longFloat, err := strconv.ParseFloat(params[1], 64)
	if err != nil {
		errors = append(errors, fmt.Errorf("failed to fetch float value in longitude string : %w", err))
		longFloat = fallbackFloat
	}
	if len(params) > 2 {
		return &MetaArea{Lat: latFloat, Long: longFloat, Post: params[2]}, errors
	} else {
		return &MetaArea{Lat: latFloat, Long: longFloat}, errors
	}
}

func bulkInsert(db *sql.DB, args []any, placeholders []string, tableAttrQuery string) error {
	query := fmt.Sprintf("INSERT INTO %s VALUES %s", tableAttrQuery, strings.Join(placeholders, ","))
	_, err := db.Exec(query, args...)
	return err
}

type SeedingFromCsvArg struct {
	DB             *sql.DB
	FileName       string
	BaseQuery      string
	ColumnSize     int
	GetPrependArgs func(line []string) []any
}

func NewSeedingFromCsvArg(db *sql.DB, fileName, baseQuery string, columnSize int, getPrependArgs func(line []string) []any) SeedingFromCsvArg {
	return SeedingFromCsvArg{db, fileName, baseQuery, columnSize, getPrependArgs}
}

func SeedingFromCsv(argument SeedingFromCsvArg) error {
	placeholder := make([]string, argument.ColumnSize)
	for i := range placeholder {
		placeholder[i] = "?"
	}
	file, err := os.Open(argument.FileName)
	if err != nil {
		return fmt.Errorf("failed to open %s : %w", argument.FileName, err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read %s : %w", argument.FileName, err)
	}
	var placeholders []string
	var args []any
	// start chunkning when there are more than thousand rows
	if len(records) > 1000 {
		for i := 0; i < len(records); i += 1000 {
			end := min(i+1000, len(records))
			for j := range len(records[i:end]) {
				placeholders = append(placeholders, "("+strings.Join(placeholder, ",")+")")
				args = append(args, argument.GetPrependArgs(records[i:end][j])...)
			}
			FileLog.Info(fmt.Sprintf("[seeding]> Start bulk chunk inserting from row %d to %d ", i, end))
			error := bulkInsert(argument.DB, args, placeholders, argument.BaseQuery)
			if error != nil {
				return fmt.Errorf("failed to bulk insert fetched rows : %w", error)
			}
			args = args[:0]
			placeholders = placeholders[:0]
		}
	} else {
		for i := range len(records) {
			placeholders = append(placeholders, "("+strings.Join(placeholder, ",")+")")
			args = append(args, argument.GetPrependArgs(records[i])...)
		}
		FileLog.Info("[seeding]> Start bulk inserting")
		error := bulkInsert(argument.DB, args, placeholders, argument.BaseQuery)
		if error != nil {
			return fmt.Errorf("failed to bulk insert fetched rows : %w", error)
		}
	}
	return nil
}

type SeedingTable int

const (
	ProvinceTable SeedingTable = iota
	CityTable
	DistrictTable
	VillageTable
)

func Seeding(table SeedingTable, db *sql.DB) error {
	switch table {
	case ProvinceTable:
		FileLog.Info("[seeding]> Start seeding province table")
		ConsoleLog.Info("Seeding province table")
		seedingArg := NewSeedingFromCsvArg(
			db,
			"csv/provinces.csv",
			"provinces (code,name,meta,created_at,updated_at)",
			5,
			func(line []string) []any {
				return NewProvince(line).toInsertArgs()
			},
		)
		err := SeedingFromCsv(seedingArg)
		return err
	case CityTable:
		FileLog.Info("[seeding]> Start seeding Cities table")
		ConsoleLog.Info("Seeding Cities table")
		seedingArg := NewSeedingFromCsvArg(
			db,
			"csv/cities.csv",
			"cities (code,province_code,name,meta,created_at,updated_at)",
			6,
			func(line []string) []any {
				return NewCity(line).toInsertArgs()
			},
		)
		err := SeedingFromCsv(seedingArg)
		return err
	case DistrictTable:
		FileLog.Info("[seeding]> Start seeding District table")
		ConsoleLog.Info("Seeding District table")
		seedingArg := NewSeedingFromCsvArg(
			db,
			"csv/districts.csv",
			"districts (code,city_code,name,meta,created_at,updated_at)",
			6,
			func(line []string) []any {
				return NewDistrict(line).toInsertArgs()
			},
		)
		err := SeedingFromCsv(seedingArg)
		return err
	case VillageTable:
		baseQuery := "villages (code,district_code,name,meta,created_at,updated_at)"
		files, err := os.ReadDir("csv/villages")
		if err != nil {
			return fmt.Errorf("failed to list vilages dir : %w", err)
		}
		FileLog.Info("[seeding]> Starting to seeding villages table")
		ConsoleLog.Info("Seeding Villages table")
		for _, file := range files {
			FileLog.Info(fmt.Sprintf("seed village file %s\n", file.Name()))
			ConsoleLog.Info(fmt.Sprintf("seed village file %s\n", file.Name()))
			seedingArg := NewSeedingFromCsvArg(
				db,
				"csv/villages/"+file.Name(),
				baseQuery,
				6,
				func(line []string) []any {
					return NewVillage(line).toInsertArgs()
				},
			)
			fileSeedErr := SeedingFromCsv(seedingArg)
			if fileSeedErr != nil {
				FileLog.Error(fmt.Sprintf("failed to seed %s because : %s", file.Name(), fileSeedErr.Error()))
			}
		}
	default:
		FileLog.Info("[seeding]> Seeding completed")
	}
	return nil
}
