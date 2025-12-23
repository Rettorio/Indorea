package main

import (
	"encoding/json"
	"reflect"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/repository"
	"rettorio/indorea/internal/request"
	"testing"
)

func TestGetVillages(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(50, "", "", "", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Failed to get Village result : %v", err)
	}
	if len(p) != 50 {
		t.Errorf("Test failed supposed to get 50 Village instead we got %d", len(p))
	}
	if p[0].Name != "KEUDE BAKONGAN" {
		t.Errorf("Expected the first list of Village should be NAMED KEUDE BAKONGAN NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "APHA" {
		t.Errorf("Expected the last list of Village should be NAMED APHA NOT %s", p[9].Name)
	}
}

func TestGetVillagesSize100(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(100, "", "", "", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Failed to get Village result : %v", err)
	}
	if len(p) != 100 {
		t.Errorf("Test failed supposed to get 100 Village instead we got %d", len(p))
	}
	if p[0].Name != "KEUDE BAKONGAN" {
		t.Errorf("Expected the first list of Village should be NAMED KEUDE BAKONGAN NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "LUAR" {
		t.Errorf("Expected the last list of Village should be NAMED LUAR NOT %s", p[len(p)-1].Name)
	}
}

func TestGetVillagesPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(50, "", "", "", "", false)
	_, meta, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Failed to get Village result : %v", err)
	}
	if meta.Limit != 50 {
		t.Errorf("Test failed meta attribute page size is 50 not %d", meta.Limit)
	}
}

func TestGetVillagesWithCursorPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(50, "1101142002", "", "", "", false)
	expectedMeta := request.NewPagination(
		"1102012011",
		50,
		true,
	)
	_, meta, err := repo.GetVillages(filter)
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

func TestGetVillagesByCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(1, "", "", "1102012011", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for Village with code 1102012011")
	}
	if p[0].Name != "KUTA BATU I" {
		t.Errorf("Test failed Village with code 1102012011 is KUTA BATU I we got %s", p[0].Name)
	}
}

func TestGetVillagesByCode2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(1, "", "", "1104022013", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for Village with code 1104022013")
	}
	if p[0].Name != "WIHNI BAKONG" {
		t.Errorf("Test failed Village with code 1104022013 is WIHNI BAKONG we got %s", p[0].Name)
	}
}

func testGetVillagesByUnknownCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(50, "", "", "140208111", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result for get Village with unknown code")
	}
}

func TestGetVillagesByName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(50, "", "TANAH MERAH", "", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed we supossed to get 2 result for Village with name TANAH MERAH")
	}
	if len(p) != 25 {
		t.Errorf("Test failed there suposesd to be 2 Village with TANAH MERAH on its name, we got %d", len(p))
	}
}

func TestGetVillagesByUnknownName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewVillageFilter(50, "", "Detroit", "", "", false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result by searching Village with unknown name")
	}
}

func TestGetVillagesByDistrict(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	districtCode := "352613"
	expectedLength := 23
	filter := request.NewVillageFilter(50, "", "", "", districtCode, false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed the province code is valid there for results is expected")
	}
	if len(p) != expectedLength {
		t.Errorf("Test failed there suposesd to be %d Village with city_code = %s on its name, we got %d", expectedLength, districtCode, len(p))
	}
}

func TestGetVillagesByDistrict2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	districtCode := "120707"
	expectedLength := 17
	filter := request.NewVillageFilter(50, "", "", "", districtCode, false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed the province code is valid there for results is expected")
	}
	if len(p) != expectedLength {
		t.Errorf("Test failed there suposesd to be %d Village with city_code = %s on its name, we got %d", expectedLength, districtCode, len(p))
	}
}

func TestGetVillagesByUnknownDistrict(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	districtCode := "70001"
	expectedLength := 0
	filter := request.NewVillageFilter(50, "", "", "", districtCode, false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) != expectedLength {
		t.Error("Test failed the province code is not valid there for no result is expected")
	}
}

func TestGetVillagesByUnknownDistrict2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	districtCode := "80001"
	expectedLength := 0
	filter := request.NewVillageFilter(50, "", "", "", districtCode, false)
	p, _, err := repo.GetVillages(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) != expectedLength {
		t.Error("Test failed the province code is not valid there for no result is expected")
	}
}
