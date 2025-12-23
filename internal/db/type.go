package db

import (
	"encoding/json"
	"fmt"
	"rettorio/indorea/internal/log"
	"strconv"
)

type Province struct {
	ID   int64     `json:"id"`
	Code int64     `json:"code"`
	Name string    `json:"name"`
	Meta *MetaArea `json:"meta,omitempty"`
}

func (p *Province) SpreadValues() []any {
	metaString := "{}"
	meta_enc, err := json.Marshal(p.Meta)
	if err == nil {
		metaString = string(meta_enc)
	} else {
		log.FileLog.Warn("[seeding]> failed to marshal area : ", err)
	}
	return []any{
		p.Code,
		p.Name,
		metaString,
	}
}

func NewProvince(csvLine []string) *Province {
	lat := csvLine[len(csvLine)-2]
	long := csvLine[len(csvLine)-1]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		log.FileLog.Warn("[seeding]> error when parsing code from province", err)
	}
	meta, errors := NewMetaArea(lat, long)
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for Province %d ", code)
			log.FileLog.Warn(logHeader, errors[i])
		}
	}
	return &Province{
		Code: code,
		Meta: meta,
		Name: csvLine[1],
	}
}

type City struct {
	ID           int64     `json:"id"`
	Code         int64     `json:"code"`
	ProvinceCode int64     `json:"province_code"`
	Name         string    `json:"name"`
	Meta         *MetaArea `json:"meta,omitempty"`
}

func (c *City) SpreadValues() []any {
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
	}
}

func NewCity(csvLine []string) *City {
	lat := csvLine[len(csvLine)-2]
	long := csvLine[len(csvLine)-1]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		log.FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	provCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		log.FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	meta, errors := NewMetaArea(lat, long)
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for City %d ", code)
			log.FileLog.Warn(logHeader, errors[i])
		}
	}
	return &City{
		Code:         code,
		ProvinceCode: provCode,
		Name:         csvLine[2],
		Meta:         meta,
	}
}

type District struct {
	ID       int64     `json:"id"`
	Code     int64     `json:"code"`
	CityCode int64     `json:"city_code"`
	Name     string    `json:"name"`
	Meta     *MetaArea `json:"meta,omitempty"`
}

func (d *District) SpreadValues() []any {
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
	}
}

func NewDistrict(csvLine []string) *District {
	lat := csvLine[len(csvLine)-2]
	long := csvLine[len(csvLine)-1]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		log.FileLog.Warn("[seeding]> error when parsing code from District", err)
	}
	cityCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		log.FileLog.Warn(
			fmt.Sprintf("[seeding]> error when parsing city_code from District %d ", code),
			err,
		)
	}
	meta, errors := NewMetaArea(lat, long)
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for district %d ", code)
			log.FileLog.Warn(logHeader, errors[i])
		}
	}
	return &District{
		Code:     code,
		CityCode: cityCode,
		Name:     csvLine[2],
		Meta:     meta,
	}
}

type Village struct {
	ID           int64     `json:"id"`
	Code         int64     `json:"code"`
	DistrictCode int64     `json:"district_code"`
	Name         string    `json:"name"`
	Meta         *MetaArea `json:"meta,omitempty"`
}

func (v *Village) SpreadValues() []any {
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
	}
}

func NewVillage(csvLine []string) *Village {
	lat := csvLine[len(csvLine)-3]
	long := csvLine[len(csvLine)-2]
	code, err := strconv.ParseInt(csvLine[0], 10, 64)
	if err != nil {
		log.FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	districtCode, err := strconv.ParseInt(csvLine[1], 0, 64)
	if err != nil {
		log.FileLog.Warn("[seeding]> error when parsing code from city", err)
	}
	meta, errors := NewMetaArea(lat, long, csvLine[len(csvLine)-1])
	if len(errors) >= 1 {
		for i := range errors {
			logHeader := fmt.Sprintf("[seeding]> error when creating meta attribute for district %d ", code)
			log.FileLog.Warn(logHeader, errors[i])
		}
	}
	return &Village{
		Code:         code,
		DistrictCode: districtCode,
		Name:         csvLine[2],
		Meta:         meta,
	}
}

type MetaArea struct {
	Lat  float64 `json:"lat"`
	Long float64 `json:"long"`
	Post string  `json:"post"`
}

const fallbackFloat = 0.0

func NewMetaAreaFromJson(metastring string) (*MetaArea, error) {
	var meta MetaArea
	err := json.Unmarshal([]byte(metastring), &meta)
	if err != nil {
		return nil, err
	}
	return &meta, nil
}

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
