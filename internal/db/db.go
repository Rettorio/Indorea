// appDb package contains all core function related to database/sqlite
package db

import (
	"database/sql"
	"fmt"
	"os"
	"rettorio/indorea/internal/log"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
	_ "modernc.org/sqlite"
)

var dbFile = "database/app.db"

func Connect() (*sql.DB, error) {
	file, err := os.OpenFile(dbFile, os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		if os.IsExist(err) {
			log.FileLog.Info("[init_db]> database/app.db is created trying to connect..")
		} else {
			return nil, err
		}
	}
	file.Close()
	tdb, err := sql.Open("libsql", "file:"+dbFile)
	if err != nil {
		log.FileLog.Error("[init_db]> failed to connect to database ", err)
		return nil, err
	}
	return tdb, err
}

func Migrate(db *sql.DB) error {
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
		log.FileLog.Info(fmt.Sprintf("executing %s table create query\n", migrate.Table))
		_, err := db.Exec(migrate.Query)
		if err != nil {
			return err
		}
		log.ConsoleLog.Info(fmt.Sprintf("%s Table created\n", migrate.Table))
	}
	return nil
}

func Seeding(table SeedingTable, db *sql.DB) error {
	switch table {
	case ProvinceTable:
		log.FileLog.Info("[seeding]> Start seeding province table")
		log.ConsoleLog.Info("Seeding province table")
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
		log.FileLog.Info("[seeding]> Start seeding Cities table")
		log.ConsoleLog.Info("Seeding Cities table")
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
		log.FileLog.Info("[seeding]> Start seeding District table")
		log.ConsoleLog.Info("Seeding District table")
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
		log.FileLog.Info("[seeding]> Starting to seeding villages table")
		log.ConsoleLog.Info("Seeding Villages table")
		for _, file := range files {
			log.FileLog.Info(fmt.Sprintf("seed village file %s\n", file.Name()))
			log.ConsoleLog.Info(fmt.Sprintf("seed village file %s\n", file.Name()))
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
				log.FileLog.Error(fmt.Sprintf("failed to seed %s because : %s", file.Name(), fileSeedErr.Error()))
			}
		}
	default:
		log.FileLog.Info("[seeding]> Seeding completed")
	}
	return nil
}
