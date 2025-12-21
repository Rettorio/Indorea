package main

import (
	"encoding/json"
	"reflect"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/repository"
	"rettorio/indorea/internal/request"
	"testing"
)

func TestGetCity(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "", "", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Failed to get City result : %v", err)
	}
	if len(p) != 10 {
		t.Errorf("Test failed supposed to get 10 City instead we got %d", len(p))
	}
	if p[0].Name != "KABUPATEN ACEH SELATAN" {
		t.Errorf("Expected the first list of City should be NAMED KABUPATEN ACEH SELATAN NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "KABUPATEN ACEH SINGKIL" {
		t.Errorf("Expected the last list of City should be NAMED KABUPATEN ACEH SINGKIL NOT %s", p[9].Name)
	}
}

func TestGetCitySize20(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 20, "", "", "", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Failed to get City result : %v", err)
	}
	if len(p) != 20 {
		t.Errorf("Test failed supposed to get 20 City instead we got %d", len(p))
	}
	if p[0].Name != "KABUPATEN ACEH SELATAN" {
		t.Errorf("Expected the first list of City should be NAMED KABUPATEN ACEH SELATAN NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "KOTA SABANG" {
		t.Errorf("Expected the last list of City should be NAMED KOTA SABANG NOT %s", p[len(p)-1].Name)
	}
}

func TestGetCityPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(2, 20, "", "", "", "")
	_, meta, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Failed to get City result : %v", err)
	}
	if meta.Page != 2 {
		t.Errorf("Test failed meta attribute current page is 2 not %d", meta.Page)
	}
	if meta.PageSize != 20 {
		t.Errorf("Test failed meta attribute page size is 20 not %d", meta.PageSize)
	}
	if meta.TotalPage != 26 {
		t.Errorf("Test failed total page for 20 size is 26 not %d", meta.TotalPage)
	}
}

func TestGetCityWithCursorPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "1225", "", "", "")
	expectedMeta := repository.MetaEndpoint{
		TotalPage: 52,
		PageSize:  10,
		LastArea:  repository.EncodeCursor("1302", []byte(repository.TempSecret)),
		Page:      0,
	}
	_, meta, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	metaJson, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("Test failed to encode resulted meta into json %v", err)
	}
	expectedMetaJson, err := json.Marshal(expectedMeta)
	if err != nil {
		t.Fatalf("Test failed to encode expected meta into json %v", err)
	}
	if !reflect.DeepEqual(meta, expectedMeta) {
		t.Errorf("Test failed MetaEndpoint isn't match expected : %s, got %s", string(expectedMetaJson), string(metaJson))
	}
}

func TestGetCityByCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 1, "", "", "1302", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for City with code 1302")
	}
	if p[0].Name != "KABUPATEN SOLOK" {
		t.Errorf("Test failed City with code 1302 is KABUPATEN SOLOK we got %s", p[0].Name)
	}
}

func TestGetCityByCode2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 1, "", "", "1310", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for City with code 1310")
	}
	if p[0].Name != "KABUPATEN DHARMASRAYA" {
		t.Errorf("Test failed City with code 1310 is KABUPATEN DHARMASRAYA we got %s", p[0].Name)
	}
}

func testGetCityByUnknownCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "", "2420840", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result for get City with unknown code")
	}
}

func TestGetCityByName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "muna", "", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed we supossed to get 2 result for City with name MUNA")
	}
	if len(p) != 2 {
		t.Errorf("Test failed there suposesd to be 2 City with MUNA on its name, we got %d", len(p))
	}
}

func TestGetCityByUnknownName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "NEWYORK CITY", "", "")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result by searching City with unknown name")
	}
}

func TestGetCityByProvince(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 20, "", "", "", "74")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed the province code is valid there for results is expected")
	}
	if len(p) != 17 {
		t.Errorf("Test failed there suposesd to be 17 City with province_code = 74 on its name, we got %d", len(p))
	}
}

func TestGetCityByProvince2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "", "", "81")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed the province code is valid there for results is expected")
	}
	if len(p) != 10 {
		t.Errorf("Test failed there suposesd to be 11 City with province_code = 81 on its name, we got %d", len(p))
	}
}

func TestGetCityByUnknownProvince(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "", "", "50")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Error("Test failed the province code is not valid there for no result is expected")
	}
}

func TestGetCityByUnknownProvince2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewCityFilter(0, 10, "", "", "", "80")
	p, _, err := repo.GetCities(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Error("Test failed the province code is not valid there for no result is expected")
	}
}
