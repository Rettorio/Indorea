// appDb package contains all core function related to database/sqlite
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"rettorio/indorea/internal/log"
	"runtime"

	_ "modernc.org/sqlite"
)

func Connect() (*sql.DB, error) {
	// write connection string
	cns := "file:" + getDbPath() + "?mode=rwc&cache=shared"
	tdb, err := sql.Open("sqlite", cns)
	if err != nil {
		log.FileLog.Error("[init_db]> failed to connect to database ", err)
		return nil, err
	}
	if err := tdb.Ping(); err != nil {
		log.FileLog.Error("[init_db]> failed to ping database ", err)
		return nil, err
	}
	return tdb, err
}

func getDbPath() string {
	// fallback path
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	defaultPath := filepath.Join(dir, "../../database/app.db")

	envPath := os.Getenv("DB_PATH")
	if envPath == "" {
		return defaultPath
	}

	// resolve relative path
	if !filepath.IsAbs(envPath) {
		rootDir := filepath.Join(dir, "../..") // project root
		return filepath.Join(rootDir, envPath)
	}

	return envPath
}

func Seeding(table SeedingTable, db *sql.DB) error {
	switch table {
	case ProvinceTable:
		log.FileLog.Info("[seeding]> Start seeding province table")
		log.ConsoleLog.Info("Seeding province table")
		seedingArg := NewSeedingFromCsvArg(
			db,
			"csv/provinces.csv",
			"provinces (code,name,meta)",
			3,
			func(line []string) []any {
				return NewProvince(line).SpreadValues()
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
			"cities (code,province_code,name,meta)",
			4,
			func(line []string) []any {
				return NewCity(line).SpreadValues()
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
			"districts (code,city_code,name,meta)",
			4,
			func(line []string) []any {
				return NewDistrict(line).SpreadValues()
			},
		)
		err := SeedingFromCsv(seedingArg)
		return err
	case VillageTable:
		baseQuery := "villages (code,district_code,name,meta)"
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
				4,
				func(line []string) []any {
					return NewVillage(line).SpreadValues()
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
