package main

import (
	"encoding/json"
	"reflect"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/repository"
	"rettorio/indorea/internal/request"
	"testing"
)

func TestGetProvince(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(1, 10, "", "", "")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Failed to get province result : %v", err)
	}
	if len(p) != 10 {
		t.Errorf("Test failed supposed to get 10 province instead we got %d", len(p))
	}
	if p[0].Name != "ACEH" {
		t.Errorf("Expected the first list of province should be NAMED ACEH NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "KEPULAUAN RIAU" {
		t.Errorf("Expected the last list of province should be NAMED KEPULAUAN RIAU NOT %s", p[9].Name)
	}
}

func TestGetProvinceSize20(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(1, 20, "", "", "")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Failed to get province result : %v", err)
	}
	if len(p) != 20 {
		t.Errorf("Test failed supposed to get 20 province instead we got %d", len(p))
	}
	if p[0].Name != "ACEH" {
		t.Errorf("Expected the first list of province should be NAMED ACEH NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "KALIMANTAN BARAT" {
		t.Errorf("Expected the last list of province should be NAMED KEPULAUAN RIAU NOT %s", p[len(p)-1].Name)
	}
}

func TestGetProvincePagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(2, 20, "", "", "")
	_, meta, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Failed to get province result : %v", err)
	}
	if meta.Page != 2 {
		t.Errorf("Test failed meta attribute current page is 2 not %d", meta.Page)
	}
	if meta.PageSize != 20 {
		t.Errorf("Test failed meta attribute page size is 20 not %d", meta.PageSize)
	}
	if meta.TotalPage != 2 {
		t.Errorf("Test failed total page for 20 size is 2 not %d", meta.TotalPage)
	}
}

func TestGetProvinceWithCursorPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(0, 10, "63", "", "")
	expectedMeta := repository.MetaEndpoint{
		TotalPage: 4,
		PageSize:  10,
		LastArea:  repository.EncodeCursor("82", []byte(repository.TempSecret)),
		Page:      0,
	}
	_, meta, err := repo.GetProvinces(filter)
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

func TestGetProvinceByCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(0, 1, "", "", "63")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for province with code 63")
	}
	if p[0].Name != "KALIMANTAN SELATAN" {
		t.Errorf("Test failed province with code 63 is KALIMANTAN SELATAN we got %s", p[0].Name)
	}
}

func TestGetProvinceByCode2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(0, 1, "", "", "96")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for province with code 96")
	}
	if p[0].Name != "PAPUA BARAT DAYA" {
		t.Errorf("Test failed province with code 96 is PAPUA BARAT DAYA we got %s", p[0].Name)
	}
}

func testGetProvinceByUnknownCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(0, 10, "", "", "2420840")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result for get province with unknown code")
	}
}

func TestGetProvinceByName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(0, 10, "", "PAPUA", "")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed we supossed to get 6 result for province with name PAPUA")
	}
	if len(p) != 6 {
		t.Errorf("Test failed there suposesd to be 6 province with PAPUA on its name, we got %d", len(p))
	}
}

func TestGetProvinceByUnknownName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewProvinceFilter(0, 10, "", "WASHINGTON DC", "")
	p, _, err := repo.GetProvinces(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result by searching province with unknown name")
	}
}
