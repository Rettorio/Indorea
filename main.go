package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

type MigrationTable struct {
	Table string
	Query string
}

func NewMigrationTable(table, query string) *MigrationTable {
	return &MigrationTable{table, query}
}

func migrating(db *sql.DB) error {
	schemaStrings := []MigrationTable{
		*NewMigrationTable("province", strings.TrimSpace(GetProvinceTableSchema())),
		*NewMigrationTable("city", strings.TrimSpace(GetCityTableSchema())),
		*NewMigrationTable("district", strings.TrimSpace(GetDistrictTableSchema())),
		*NewMigrationTable("village", strings.TrimSpace(GetVillageTableSchema())),
		*NewMigrationTable("cityIndex", strings.TrimSpace(GetCityTableIndexQuery())),
		*NewMigrationTable("districtIndex", strings.TrimSpace(GetDistrictTableIndexQuery())),
		*NewMigrationTable("villageIndex", strings.TrimSpace(GetVillageTableIndexQuery())),
	}
	for _, migrate := range schemaStrings {
		fmt.Printf("executing %s table create query\n", migrate.Table)
		_, err := db.Exec(migrate.Query)
		if err != nil {
			return err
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

func seeding(table SeedingTable, db *sql.DB) error {
	switch table {
	case ProvinceTable:
		fmt.Println("Start seeding province table")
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
		fmt.Println("Start seeding Cities table")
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
		fmt.Println("Start seeding District table")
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
		fmt.Println("Starting to seeding villages table")
		for _, file := range files {
			fmt.Printf("seed village file %s\n", file.Name())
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
				fmt.Printf("failed to seed %s because : %s\n", file.Name(), fileSeedErr.Error())
			}
		}
	default:
		fmt.Println("Seeding completed")
	}
	return nil
}

func main() {
	fmt.Println("Hello Indorea!")
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("failed to get current path")
	}
	db, err := sql.Open("sqlite", "file:"+dir+"/database/area.db")
	if err != nil {
		fmt.Println("failed to open database")
	}
	defer func() {
		if closeError := db.Close(); closeError != nil {
			fmt.Println("Error closing database", closeError)
			if err == nil {
				err = closeError
			}
		}
	}()
	fmt.Println("Building sqlite db schema...")
	err = migrating(db)
	if err != nil {
		fmt.Println("error when migrating :", err)
	}
	err = seeding(ProvinceTable, db)
	if err != nil {
		fmt.Println(err)
	}
	err = seeding(CityTable, db)
	if err != nil {
		fmt.Println(err)
	}
	err = seeding(DistrictTable, db)
	if err != nil {
		fmt.Println(err)
	}
	err = seeding(VillageTable, db)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("Program completed")
}
