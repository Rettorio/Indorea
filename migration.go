package main

import (
	"database/sql"
	"fmt"
	"strings"
)

func GetProvinceTableSchema() string {
	return `CREATE TABLE provinces (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(2) NOT NULL UNIQUE,
			  name TEXT NOT NULL,
			  meta TEXT,
			  created_at TIMESTAMP NULL,
			  updated_at TIMESTAMP NULL)`
}

func GetCityTableSchema() string {
	return `CREATE TABLE cities (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(4) NOT NULL UNIQUE,
			  province_code CHAR(2) NOT NULL,
			  name TEXT NOT NULL,
			  meta TEXT,
			  created_at TIMESTAMP,
			  updated_at TIMESTAMP,
			  FOREIGN KEY (province_code)
			    REFERENCES provinces(code)
			    ON DELETE RESTRICT
			    ON UPDATE CASCADE)`
}

func GetDistrictTableSchema() string {
	return `CREATE TABLE districts (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(7) NOT NULL UNIQUE,
			  city_code CHAR(4) NOT NULL,
			  name TEXT NOT NULL,
			  meta TEXT,
			  created_at TIMESTAMP,
			  updated_at TIMESTAMP,
			  FOREIGN KEY (city_code)
			    REFERENCES cities(code)
			    ON DELETE RESTRICT
			    ON UPDATE CASCADE)`
}

func GetVillageTableSchema() string {
	return `CREATE TABLE villages (
			  id INTEGER PRIMARY KEY AUTOINCREMENT,
			  code CHAR(10) NOT NULL UNIQUE,
			  district_code CHAR(7) NOT NULL,
			  name TEXT NOT NULL,
			  meta TEXT,
			  created_at TIMESTAMP,
			  updated_at TIMESTAMP,
			  FOREIGN KEY (district_code)
			    REFERENCES districts(code)
			    ON DELETE RESTRICT
				ON UPDATE CASCADE)`
}

func GetVillageTableIndexQuery() string {
	return `CREATE INDEX idx_villages_district_code
  ON villages (district_code)`
}

func GetDistrictTableIndexQuery() string {
	return `CREATE INDEX idx_districts_city_code
  ON districts (city_code)`
}

func GetCityTableIndexQuery() string {
	return `CREATE INDEX idx_cities_province_code
  ON cities (province_code)`
}

func Migrating(db *sql.DB) error {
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
		FileLog.Info(fmt.Sprintf("executing %s table create query\n", migrate.Table))
		_, err := db.Exec(migrate.Query)
		if err != nil {
			return err
		}
		ConsoleLog.Info(fmt.Sprintf("%s Table created\n", migrate.Table))
	}
	return nil
}
