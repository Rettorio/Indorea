package main

import (
	"encoding/json"
	"reflect"
	"rettorio/indorea/internal/db"
	"rettorio/indorea/internal/repository"
	"rettorio/indorea/internal/request"
	"testing"
)

func TestGetDistrict(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(10, "", "", "", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Failed to get District result : %v", err)
	}
	if len(p) != 10 {
		t.Errorf("Test failed supposed to get 10 District instead we got %d", len(p))
	}
	if p[0].Name != "BAKONGAN" {
		t.Errorf("Expected the first list of District should be NAMED BAKONGAN NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "PASIE RAJA" {
		t.Errorf("Expected the last list of District should be NAMED PASIE RAJA NOT %s", p[9].Name)
	}
}

func TestGetDistrictSize20(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(20, "", "", "", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Failed to get District result : %v", err)
	}
	if len(p) != 20 {
		t.Errorf("Test failed supposed to get 20 District instead we got %d", len(p))
	}
	if p[0].Name != "BAKONGAN" {
		t.Errorf("Expected the first list of District should be NAMED BAKONGAN NOT %s", p[0].Name)
	}
	if p[len(p)-1].Name != "LAWE SIGALA-GALA" {
		t.Errorf("Expected the last list of District should be NAMED LAWE SIGALA-GALA NOT %s", p[len(p)-1].Name)
	}
}

func TestGetDistrictPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(20, "", "", "", "", false)
	_, meta, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Failed to get District result : %v", err)
	}
	if meta.Limit != 20 {
		t.Errorf("Test failed meta attribute page size is 20 not %d", meta.Limit)
	}
}

func TestGetDistrictWithCursorPagination(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(20, "110110", "", "", "", false)
	expectedMeta := request.NewPagination(
		"110212",
		20,
		true,
	)
	_, meta, err := repo.GetDistricts(filter)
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

func TestGetDistrictByCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(1, "", "", "110202", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for District with code 110202")
	}
	if p[0].Name != "LAWE SIGALA-GALA" {
		t.Errorf("Test failed District with code 110202 is LAWE SIGALA-GALA we got %s", p[0].Name)
	}
}

func TestGetDistrictByCode2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(1, "", "", "140204", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) == 0 {
		t.Fatal("Test failed we supossed to get 1 result for District with code 140204")
	}
	if p[0].Name != "PASIR PENYU" {
		t.Errorf("Test failed District with code 140204 is PASIR PENYU we got %s", p[0].Name)
	}
}

func testGetDistrictByUnknownCode(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(10, "", "", "140208111", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result for get District with unknown code")
	}
}

func TestGetDistrictByName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(10, "", "SINGKAWANG", "", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed we supossed to get 5 result for District with name SINGKAWANG")
	}
	if len(p) != 5 {
		t.Errorf("Test failed there suposesd to be 5 District with SINGKAWANG on its name, we got %d", len(p))
	}
}

func TestGetDistrictByUnknownName(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	filter := request.NewDistrictFilter(10, "", "Detroit", "", "", false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) > 0 {
		t.Fatal("Test failed we supossed to get 0 result by searching District with unknown name")
	}
}

func TestGetDistrictByCity(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	cityCode := "6172"
	expectedLength := 5
	filter := request.NewDistrictFilter(10, "", "", "", cityCode, false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed the province code is valid there for results is expected")
	}
	if len(p) != expectedLength {
		t.Errorf("Test failed there suposesd to be %d District with city_code = %s on its name, we got %d", expectedLength, cityCode, len(p))
	}
}

func TestGetDistrictByCity2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	cityCode := "3204"
	expectedLength := 20
	filter := request.NewDistrictFilter(20, "", "", "", cityCode, false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) <= 0 {
		t.Fatal("Test failed the province code is valid there for results is expected")
	}
	if len(p) != expectedLength {
		t.Errorf("Test failed there suposesd to be %d District with city_code = %s on its name, we got %d", expectedLength, cityCode, len(p))
	}
}

func TestGetDistrictByUnknownCity(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	cityCode := "70001"
	expectedLength := 0
	filter := request.NewDistrictFilter(10, "", "", "", cityCode, false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) != expectedLength {
		t.Error("Test failed the province code is not valid there for no result is expected")
	}
}

func TestGetDistrictByUnknownCity2(t *testing.T) {
	db, err := db.Connect("../database/app.db")
	if err != nil {
		t.Fatalf("Failed to get db instance : %v", err)
	}
	repo := repository.NewRepository(db)
	cityCode := "80001"
	expectedLength := 0
	filter := request.NewDistrictFilter(10, "", "", "", cityCode, false)
	p, _, err := repo.GetDistricts(filter)
	if err != nil {
		t.Fatalf("Test Failed : %v", err)
	}
	if len(p) != expectedLength {
		t.Error("Test failed the province code is not valid there for no result is expected")
	}
}
