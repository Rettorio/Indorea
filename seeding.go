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

// type DbTable interface {
// 	toInsertArgs() []any
// }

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
		fmt.Println("failed to marshal area : ", err)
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
		fmt.Println("error when parsing code from province", err)
	}
	meta, err := NewMetaArea(lat, long)
	if err != nil {
		fmt.Println("error when creating met attribute for province", err)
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
		fmt.Println("error when parsing code from city", err)
	}
	provCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		fmt.Println("error when parsing code from city", err)
	}
	meta, err := NewMetaArea(lat, long)
	if err != nil {
		fmt.Println("error when creating met attribute for city", err)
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
		fmt.Println("error when parsing code from District", err)
	}
	cityCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		fmt.Println("error when parsing code from District", err)
	}
	meta, err := NewMetaArea(lat, long)
	if err != nil {
		fmt.Println("error when creating meta attribute for district", err)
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
		fmt.Println("error when parsing code from city", err)
	}
	districtCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		fmt.Println("error when parsing code from city", err)
	}
	meta, err := NewMetaArea(lat, long, csvLine[len(csvLine)-1])
	if err != nil {
		fmt.Println("error when creating met attribute for city", err)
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

func NewMetaArea(params ...string) (meta *MetaArea, err error) {
	latFloat, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		fmt.Println("failed to fetch float value in latitude string")
		latFloat = fallbackFloat
	}
	longFloat, err := strconv.ParseFloat(params[1], 64)
	if err != nil {
		fmt.Println("failed to fetch float value in longitude string")
		longFloat = fallbackFloat
	}
	if len(params) > 2 {
		return &MetaArea{Lat: latFloat, Long: longFloat, Post: params[2]}, nil
	} else {
		return &MetaArea{Lat: latFloat, Long: longFloat}, nil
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
			fmt.Printf("Start bulk chunk inserting from row %d to %d\n", i, end)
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
		fmt.Println("Start bulk inserting...")
		error := bulkInsert(argument.DB, args, placeholders, argument.BaseQuery)
		if error != nil {
			return fmt.Errorf("failed to bulk insert fetched rows : %w", error)
		}
	}
	return nil
}
